# pdf-merger

Merge every PDF in the `input` folder into `output/merged.pdf`, in alphabetical order by filename. No install step: copy this folder and run it.

## Usage

1. Copy this folder anywhere.
2. Put the PDFs you want to merge into `input`.
3. Double-click `run.bat`.

The program writes `output/merged.pdf` and replaces that file on the next run. After a successful merge, the PDFs in `input` are deleted. Only `.pdf` files in `input` itself are included; subfolders are skipped. Names are compared without regard to case (`a.pdf` comes before `B.pdf`).

`pdf-merger.exe` is a Windows program. From a terminal in this folder you can also run:

```bat
pdf-merger.exe
```

Optional flags: `-input` and `-output` (defaults are `input` and `output`).

## Rebuild

If you have Go installed and want to rebuild the program:

```bat
go build -o pdf-merger.exe .
```
