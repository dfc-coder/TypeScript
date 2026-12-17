# Dou bridge

This package is maintained by the Dou project in the thin fork of [Microsoft TypeScript](https://github.com/microsoft/TypeScript). Other compiler sources are preserved upstream.

## API

- `ParseTypeScript`: parse in-memory TypeScript and return the official binary SourceFile encoding.
- `OpenProgram`: build the official Program with Dou's compiler options, a read-only `os.Root` filesystem, and embedded TypeScript libraries.
- `SourceFileNames`, `SyntacticDiagnostics`, `SourceFile`, `Close`: direct calls, no subprocess, JSON-RPC, Base64, or JavaScript emit.

The Program API deliberately performs syntactic diagnostics rather than semantic type checking. A missing import may be absent from the program without a syntactic diagnostic; Dou's module loader remains responsible for enforcing its import contract. The bridge does not run external content mappers.

## Limitations

The filesystem boundary uses Go's `os.Root`, not an OS sandbox. Mounts and filesystem-specific special behavior are outside its guarantee; a concurrent change to a special file can still block a read. Program construction is synchronous. The context is forwarded to the upstream compiler; cancellation is cooperative, not a forced interruption. Compiler panics, memory use, and process-level isolation must be considered before production adoption. Case sensitivity is inferred from the entry path; cross-platform parity must be tested.

## Maintenance

- `main`: unmodified mirror of Microsoft TypeScript.
- `dou-integration`: validated upstream revision plus the bridge.
- Initial upstream revision: `cf7b9361a33fa0c8e1afa3cf45fde29c9ab23ec0`.
- Keep the upstream Go module path so internal Go imports remain valid.
- The port to upstream `936387e23bdb49cda89ab1bd81b8e04b2a7eb077` uses rooted path types, context-aware Program construction, and binary AST protocol 10. The exported bridge signatures remain unchanged; consumers must accept the upstream protocol version.
- Test candidate upstream revisions on a separate branch before advancing the integration branch or changing Dou's dependency pin. If the AST protocol changes, update the Dou adapter in the corresponding change.
- Preserve upstream licensing and notices.
