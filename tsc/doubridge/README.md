# Dou bridge

This package is maintained by the Dou project in the thin fork of [Microsoft TypeScript](https://github.com/microsoft/TypeScript). All other compiler sources are preserved upstream.

## API status

`ParseTypeScript` accepts normalized absolute file names and in-memory TypeScript source, returning the official binary SourceFile encoding. It does not create a Program or resolve imports. Its parser diagnostics are not equivalent to the complete compiler syntactic diagnostics API. Dou must validate the binary AST protocol.

## Maintenance

- `main`: unmodified mirror of Microsoft TypeScript.
- `dou-integration`: validated upstream revision plus the bridge.
- Initial upstream revision: `cf7b9361a33fa0c8e1afa3cf45fde29c9ab23ec0`.
- Keep the upstream Go module path so internal Go imports remain valid.
- Test candidate upstream revisions on a separate branch before advancing the integration branch or changing Dou's dependency pin. If the AST protocol changes, update the Dou adapter in the corresponding change.
- Preserve the repository's upstream license and notices.

Do not enable external code execution or unrestricted filesystem access in a future Program-level bridge.
