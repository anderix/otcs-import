# Go for Java and C# developers

This is a crash course in Go aimed at someone who already writes Java or C# well. It skips the basics you already own — types, loops, functions, scope — and concentrates on where Go's model differs from what you're used to, so the surprises don't cost you an afternoon. Wherever possible it points at real code in this repository, because reading working code beats reading prose.

If you'd rather learn by reading than sit through a tutorial, two resources fit that exactly. "Learn Go in Y Minutes" (<https://learnxinyminutes.com/docs/go/>) is the entire language as one heavily-commented Go file you can skim in twenty minutes — ideal when you already know how to program. "Go by Example" (<https://gobyexample.com>) is a set of short, runnable, annotated snippets, so when you need "how do I read a file" or "how do channels work" you see working code immediately. Keep a cheat sheet like <https://devsheets.io/sheets/go> open for quick recall. When you want the idioms and the "why," Effective Go (<https://go.dev/doc/effective_go>) is the canonical read, and the whole standard library is documented and searchable at <https://pkg.go.dev>. The interactive tour (<https://go.dev/tour>) is there if you want hands-on, but you can skip straight to its concurrency chapter rather than starting at the beginning.

## The one-paragraph mental shift

Go is deliberately small. There are no classes, no inheritance, no exceptions, no generics-everywhere, no annotations, no constructors, and no `null` for value types. What replaces all of that is a handful of orthogonal features — structs, methods, interfaces, multiple return values, and goroutines — that compose. Coming from the richness of Java or C#, your instinct will be to look for the feature you'd normally reach for; usually the answer is "Go doesn't have it, and here's the simpler thing it does instead." Lean into the smallness rather than fighting it.

## Concept map

| Java / C# | Go | Note |
|-----------|-----|------|
| class with fields | `struct` | Data only. Behavior is attached separately. |
| method on a class | method with a *receiver* | `func (w *importWriter) write() error` — the receiver `w` is the "this". |
| constructor | ordinary function, by convention `newX` | `newImportWriter()` returns `*importWriter`. No special syntax. |
| `public` / `private` | capitalized vs lowercase name | `Write` is exported; `write` is package-private. Visibility is spelling. |
| interface (implements) | interface (implicit) | A type satisfies an interface just by having the methods. No `implements` keyword. |
| inheritance | embedding (composition) | Struct embeds another struct/interface; no subclassing. |
| exceptions / try-catch | `error` return values | `if err != nil { return err }` — the dominant pattern in this repo. |
| `null` | `nil` (only for pointers, slices, maps, channels, funcs, interfaces) | Value types can't be nil; they have a zero value instead. |
| `Optional<T>` / nullable | zero values, or `(T, bool)` | `creationTime` returns `(time.Time, bool)` — the bool says "was it found". |
| `var x = new ArrayList<>()` | `var x []T` or `make([]T, ...)` | A nil slice is already usable with `append`. |
| generics (`<T>`) | generics (`[T any]`) | Exist since Go 1.18 but used sparingly; reach for them last, not first. |
| threads / `Task` / `async` | goroutines and channels | `go f()` starts a goroutine; channels pass values between them. |
| Maven / NuGet | Go modules (`go.mod`) | One `go.mod` per module pins the module path and Go version. |
| `mvn` / `dotnet` | the `go` command | `go build`, `go test`, `go run`, `go fmt`, `go vet`, `go mod`. |

## The differences that actually bite

**No classes — structs plus methods.** Look at `writer.go`. `importWriter` is a struct holding plain fields. Its behavior lives in functions whose *receiver* is `*importWriter`. There is no `class` keyword tying data and behavior together; the receiver is the only link. A method with a pointer receiver (`*importWriter`) can mutate the struct; a value receiver gets a copy. When in doubt, and especially when the method mutates or the struct is large, use a pointer receiver.

**Constructors are a convention, not a feature.** `newImportWriter()` is just a function that builds a struct, sets sensible defaults, and returns a pointer. There is no `new` operator that calls it for you (Go's built-in `new` only allocates zeroed memory and is rarely what you want). If a type is fine at its zero value, you may not need a constructor at all.

**Errors are values you check, not exceptions you catch.** This is the biggest day-one adjustment. Functions that can fail return an `error` as their last return value, and you handle it right there. You'll see this everywhere in `main.go` and `writer.go`:

```go
f, err := os.Create(w.outputFile())
if err != nil {
    return err
}
```

There is no stack-unwinding `throw`. `panic` exists but is for truly unrecoverable situations (programmer bugs), not control flow — treat it like you'd treat crashing the process, not like an exception. The verbosity is the point: every error path is visible in the code.

**Multiple return values instead of out-params or tuples.** `creationTime(fi)` returns `(time.Time, bool)`. This is idiomatic — the second value reports presence or success. You'll also see `value, ok := someMap[key]` and `value, err := someCall()`. Use the blank identifier `_` to discard one you don't need.

**Zero values mean less defensive code.** Every type has a useful zero value: `0` for numbers, `""` for strings, `false` for bools, and `nil` for pointers/slices/maps. A freshly declared `var records []fileRecord` is a nil slice that you can `append` to immediately — no `new ArrayList<>()` ceremony. This is why `newImportWriter` only sets the two fields that need non-zero defaults.

**`defer` instead of try-finally / using.** `defer` schedules a call to run when the surrounding function returns, which is how Go does cleanup. This repo handles file closing explicitly via `flushClose` because it reopens files mid-loop, but in most code you'll write `f, err := os.Open(...); defer f.Close()` right after opening. Think of it as `finally`, or C#'s `using`, but attached to a statement rather than a block.

**Interfaces are structural and implicit.** You never declare that a type implements an interface; if it has the right methods, it satisfies it. This means interfaces are usually defined by the *consumer*, small (often one method), and added late. Don't design an elaborate interface hierarchy up front the way you might in Java.

**Composition, not inheritance.** There is no `extends`. To reuse behavior you *embed* one struct inside another and its methods get promoted. If you find yourself wanting a base class, you almost always want embedding or a small interface instead.

**Pointers, but no pointer arithmetic.** Go has pointers (`*T`, `&x`) and you'll pass them to mutate shared state or avoid copying, but you cannot do arithmetic on them and there's a garbage collector, so no manual frees. The `*importWriter` receiver is a pointer so the methods mutate the same writer rather than copies.

**Formatting is not a debate.** `gofmt` (run by `go fmt`) defines the one true layout — tabs, brace placement, spacing — and the whole ecosystem uses it. Don't hand-format; let the tool do it, and configure your editor to run it on save. `go vet` catches a class of likely mistakes; run both before you push.

**Build tags select files per platform.** This repo has `ctime_windows.go` and `ctime_other.go`, each starting with a `//go:build` line. The compiler includes only the file matching the target OS, so `creationTime` has a Windows implementation and a fallback, chosen automatically at build time. It's Go's clean answer to `#if` platform blocks.

## Concurrency, in one breath

This tool is single-threaded, so concurrency doesn't appear in the code, but it's Go's headline feature and worth orienting on. `go someFunc()` launches a goroutine — a function running concurrently, far cheaper than an OS thread. Goroutines communicate by passing values over *channels* (`ch <- v` to send, `<-ch` to receive) rather than by sharing memory and locking, though `sync.Mutex` exists when you need it. The slogan is "don't communicate by sharing memory; share memory by communicating." When you reach a problem that wants parallelism, read the concurrency section of the tour before reaching for it.

## A suggested first read of this repo

Start in `main.go` and follow the flow: argument handling, then `walk`, which uses `filepath.WalkDir` to visit every file and calls `w.append` for each. Then read `writer.go` top to bottom — the struct, its constructor, and `write`, which is the most interesting function (it batches records across numbered output files). Finally glance at the two `ctime_*.go` files to see build tags in action. It's a small codebase on purpose; you can hold all of it in your head, which makes it a good place to try the patterns above on your own change.
