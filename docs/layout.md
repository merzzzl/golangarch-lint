# Layout

[Documentation index](README.md)

Layout is a closed description of permitted Go source paths. Every selected,
non-excluded source within a layout must reach a file leaf; otherwise lint
reports `layout-unmatched`. This is not a policy for empty directories or non-Go
files. Allowed files need not exist.

```yaml
layouts:
  service: &service
    - for: [package.go]
      types: [Service]
      funcs: [New]
    - for: [run.go]
      funcs: ["Service.*"]
rules:
  - for: ["internal/services/*"]
    layout: *service
```

Branches with `layout` match directories. Their nested `for` is relative to
each matched directory. Leaves match files; a leaf such as `handlers/*.go` can
span multiple path segments directly. Branches cannot contain declarations.
Sibling rules never inherit permissions from each other.

Missing layout means no placement/declaration checks. Explicit `layout: []`
permits no sources. A leaf without declaration lists permits a file containing
no top-level declarations. There is no single-declaration limit, special
binding mode, required filename or consolidation warning.

Exact `*` is the fallback leaf/branch selector. Use it for generic rules next
to specific filenames; `*.go` is ordinary and will overlap specific filenames.
See [selection](for.md).

Package names must match the directory basename; `main` and the root package
are exempt. This check uses source AST, not package compilation.

## Declaration lists

File leaves explicitly allow `types`, `vars`, `consts`, `funcs`.
Omitted, null and `[]` forbid a kind; `["*"]` permits every name.
All type declarations belong to `types`: structs, interfaces, aliases and other
named types. Every name in a grouped declaration counts. Fields, interface
method entries and local declarations are not checked.

Ordinary functions match `Run`; methods match `Service.Run`, regardless of
value/pointer/generic receiver syntax. `Service.*` allows only that receiver's
methods. `Service.[A-Z]*` restricts the method part to ASCII-public names.
`[A-Z]*` checks the beginning of the whole string and also matches Service.run.
Receiver type existence, input/output types and compilation are not checked
by declaration-name policies.

```yaml
layout:
  - for: ["*"]
    types: ["${public_prefix}"]
    vars: ["${private_prefix}*"]
    funcs: ["${public_prefix}.*", "${private_prefix}*"]
```

For `foo_bar.go`, public prefix is `F[oO][oO][bB][aA][rR]`, private prefix is
`f[oO][oO][bB][aA][rR]`. Remove `.go` and non-letter/digit separators; fix the
first letter's case and permit both simple Unicode cases thereafter. Digits
stay literal. Platform suffixes are not removed. There is no implicit trailing
star. Prefix use with an empty stem or a leading non-letter gives `layout-prefix`.

All matching declaration policies must pass independently. Permission in one
does not exempt another policy, imports, layout coverage or package naming.
