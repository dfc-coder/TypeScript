package doubridge

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/microsoft/TypeScript/tsc/internal/api/encoder"
	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/bundled"
	"github.com/microsoft/TypeScript/tsc/internal/compiler"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/locale"
	"github.com/microsoft/TypeScript/tsc/internal/scanner"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"github.com/microsoft/TypeScript/tsc/internal/tsoptions"
)

// Program owns an official compiler Program and its read-only rooted filesystem.
// Call Close when done. Like the compiler API, its operations are synchronous;
// cancellation is propagated to the compiler, not a hard interruption of parsing.
type Program struct {
	program *compiler.Program
	fs      *rootFS
}

// Diagnostic contains a compiler diagnostic with one-based UTF-16 line/column.
// A diagnostic without a source location has zero line and column.
type Diagnostic struct {
	FileName string
	Code     int32
	Category int
	Line     int
	Column   int
	Message  string
}

// OpenProgram creates the same syntax-checking compiler configuration as Dou's
// subprocess frontend: noLib, allowJs, and forced module detection. The compiler
// can read the module root and its own embedded libraries, but cannot write,
// access the unrestricted OS filesystem, or invoke content mappers.
func OpenProgram(ctx context.Context, rootPath, entryPath string) (*Program, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rootName, err := filepath.Abs(rootPath)
	if err != nil {
		return nil, err
	}
	entryName, err := filepath.Abs(entryPath)
	if err != nil {
		return nil, err
	}
	entry, ok := tspath.TryRootedFilePathFromNormalized(filepath.ToSlash(entryName))
	if !ok {
		return nil, fmt.Errorf("typescript: invalid rooted entry path %q", entryName)
	}
	rooted, ok := tspath.TryRootedPathFromNormalized(filepath.ToSlash(rootName))
	if !ok {
		return nil, fmt.Errorf("typescript: invalid rooted module directory %q", rootName)
	}
	cwd := tspath.RootedDirectoryPathFromPath(rooted)
	if !bundled.Embedded {
		return nil, fmt.Errorf("typescript: embedded standard libraries are required")
	}
	root, err := os.OpenRoot(rootName)
	if err != nil {
		return nil, fmt.Errorf("typescript: open module root: %w", err)
	}
	keep := false
	defer func() {
		if !keep {
			_ = root.Close()
		}
	}()

	fs := newRootFS(root, rootName, entryName)
	if !fs.FileExists(entry) {
		return nil, fmt.Errorf("typescript: entry %q is not a readable regular file inside module root", entry)
	}

	host := compiler.NewCompilerHost(bundled.WrapFS(fs), bundled.LibPath(), nil, nil, nil)
	config := tsoptions.NewParsedCommandLine(&core.CompilerOptions{
		NoLib:           core.TSTrue,
		AllowJs:         core.TSTrue,
		ModuleDetection: core.ModuleDetectionKindForce,
	}, []tspath.RootedFilePath{entry}, nil, cwd, fs.CaseSensitivity())
	p, err := compiler.NewProgram(ctx, compiler.ProgramOptions{
		ProgramConfig: compiler.ProgramConfig{Config: config},
		ProgramHosts:  compiler.ProgramHosts{Host: host},
	})
	if err != nil {
		return nil, fmt.Errorf("typescript: create compiler Program: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if p.GetSourceFile(entry) == nil {
		return nil, fmt.Errorf("typescript: compiler returned no SourceFile for %q", entry)
	}
	keep = true
	return &Program{program: p, fs: fs}, nil
}

// Close releases the root handle. The Program must not be used afterward.
func (p *Program) Close() error {
	return p.fs.root.Close()
}

// SourceFileNames lists the files discovered by Microsoft's module resolver.
func (p *Program) SourceFileNames() []string {
	files := p.program.GetSourceFiles()
	names := make([]string, len(files))
	for i, file := range files {
		names[i] = file.FileName().AsString()
	}
	return names
}

// SyntacticDiagnostics returns official syntactic diagnostics for the named
// file, or the entire program when fileName is empty. It does not type-check.
func (p *Program) SyntacticDiagnostics(ctx context.Context, fileName string) ([]Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var source *ast.SourceFile
	if fileName != "" {
		name, ok := tspath.TryRootedFilePathFromNormalized(filepath.ToSlash(fileName))
		if !ok {
			return nil, fmt.Errorf("typescript: invalid rooted source path %q", fileName)
		}
		source = p.program.GetSourceFile(name)
		if source == nil {
			return nil, fmt.Errorf("typescript: source file not found: %q", fileName)
		}
	}
	ctx = core.WithCheckerLifetime(ctx, core.CheckerLifetimeDiagnostics)
	raw := p.program.GetSyntacticDiagnostics(ctx, source)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	result := make([]Diagnostic, 0, len(raw))
	for _, d := range raw {
		item := Diagnostic{Code: d.Code(), Category: int(d.Category()), Message: d.Localize(locale.Default)}
		if file := d.File(); file != nil {
			item.FileName = file.FileName().AsString()
			pos := max(0, min(d.Pos(), len(file.Text())))
			line, column := scanner.GetECMALineAndUTF16CharacterOfPosition(file, pos)
			item.Line, item.Column = line+1, int(column)+1
		}
		result = append(result, item)
	}
	return result, nil
}

// SourceFile returns the official binary SourceFile encoding without Base64 or
// an IPC transport. Call SyntacticDiagnostics before decoding invalid source.
func (p *Program) SourceFile(ctx context.Context, fileName string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	name, ok := tspath.TryRootedFilePathFromNormalized(filepath.ToSlash(fileName))
	if !ok {
		return nil, fmt.Errorf("typescript: invalid rooted source path %q", fileName)
	}
	file := p.program.GetSourceFile(name)
	if file == nil {
		return nil, fmt.Errorf("typescript: source file not found: %q", fileName)
	}
	data, _, err := encoder.EncodeSourceFile(file)
	if err != nil {
		return nil, fmt.Errorf("typescript: encode SourceFile: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return data, nil
}
