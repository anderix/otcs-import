# otcs-import

A small command-line tool that walks a directory tree and generates [OpenText Content Server](https://www.opentext.com/) XML import control files. For every file it finds, it emits a `<node>` entry describing where the file lives on disk and where it should land in Content Server, then splits the result into numbered batch files so very large imports stay manageable.

This is a Go port of an older C# utility (`ImportDirectory` / `ImportWriter`). Windows is the primary target; the tool also builds and runs on Linux and macOS.

## Building

With [Go](https://go.dev/dl/) 1.24 or newer installed:

```bash
go build -o otcs-import .      # produces otcs-import (or otcs-import.exe on Windows)
```

There is nothing else to install. The original C# version depended on `ZetaLongPaths` to cope with Windows' 260-character path limit; Go's standard library handles long paths directly, so that dependency is gone.

## Usage

```bash
otcs-import <source-root> <content-server-path> [output-file] [files-per-batch]
```

| Argument | Required | Default | Meaning |
|----------|----------|---------|---------|
| `source-root` | yes | — | Folder on disk to read files from. |
| `content-server-path` | yes | — | Content Server path that replaces the source root in the output. |
| `output-file` | no | `controlfile` | Base name for the generated files. A trailing `.xml` is stripped. |
| `files-per-batch` | no | `1000` | Maximum `<node>` entries per output file. |

Output files are named `<output-file>_<n>.xml`, starting at `_0`. For example, an import of 2,500 files with the default batch size produces `controlfile_0.xml`, `controlfile_1.xml`, and `controlfile_2.xml`.

### Example

```bash
otcs-import "C:\data\source" "Enterprise:Documents" import.xml 1000
```

For each file under `C:\data\source`, the tool writes a node whose location is the file's folder with `C:\data\source` swapped for `Enterprise:Documents` and the path separators turned into colons (Content Server's separator).

## A note on timestamps

Each node records a `created` and `modified` time. On Windows the tool reads the file's real creation time and uses whichever is earlier, the creation or last-modified time, matching the original utility. Outside Windows, file creation time isn't reliably available, so the tool falls back to the modification time for both. The per-OS handling lives in `ctime_windows.go` and `ctime_other.go`, selected automatically at build time.
