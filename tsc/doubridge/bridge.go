// Package doubridge exposes a minimal in-process boundary for the Dou runtime.
// This package is an addition maintained by the Dou project; upstream compiler code is unchanged.
package doubridge

import (
	"fmt"

	"github.com/microsoft/TypeScript/tsc/internal/api/encoder"
	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/parser"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
)

// ParseTypeScript parses in-memory TypeScript source and returns the official
// binary SourceFile encoding. This intentionally does not build a Program,
// resolve modules, perform type checking, or access the filesystem.
func ParseTypeScript(fileName, source string) ([]byte, error) {
	name, ok := tspath.TryRootedFilePathFromNormalized(fileName)
	if !ok {
		return nil, fmt.Errorf("typescript: expected a normalized absolute file name: %q", fileName)
	}

	file := parser.ParseSourceFile(ast.SourceFileParseOptions{
		FileName: name,
		PathKey:  tspath.CaseSensitive.PathKey(name.AsPath()),
	}, source, core.ScriptKindTS)
	if diagnostics := file.Diagnostics(); len(diagnostics) != 0 {
		return nil, fmt.Errorf("typescript: %d parse diagnostics", len(diagnostics))
	}
	data, _, err := encoder.EncodeSourceFile(file)
	if err != nil {
		return nil, fmt.Errorf("typescript: encode SourceFile: %w", err)
	}
	return data, nil
}
