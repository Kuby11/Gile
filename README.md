# Gile

A small Go app that shows what takes the space of a disk and helps to
free it. Written with a native UI made with
[MyGo](https://github.com/egoist/mygo).

- **Disk**: a tree of folders and files, the largest first, and a map where
  every file is a tile as large as the file. Click a file or folder in either
  to open, copy, cut or delete it, and more.
- **Unused files**: large files not used for long, to tick and move to the
  Recycle Bin.
- **Clean up**: caches of Windows and applications, the Recycle Bin, and the
  cache, offline websites, cookies and history of 27 browsers, as far as they
  have them.
- **Auto clean**: clears the caches and folders you choose, on a schedule.

## Getting started

You need [Git](https://git-scm.com/downloads) and
[Go](https://go.dev/dl/) 1.21 or newer. Go downloads the exact version the
project uses, and all dependencies, by itself. No C compiler is needed.

1. Clone the project, with the address of its repository:

   ```sh
   git clone https://github.com/Kuby11/Gile
   cd gile
   ```

2. Run it from the source:

   ```sh
   go run .
   ```

3. Or build the app, then start it:

   ```sh
   go tool mygo build -skip-installer
   & "build/windows-amd64/Gile.exe"
   ```

   The `&` is for PowerShell. You can also double-click the file. Leave out
   `-skip-installer` to make an installer too.

The schedule of **Auto clean** can only be saved in a built app, not with
`go run`.

### While developing

```sh
go tool mygo dev   # run, and restart on changes
go test ./...      # run the tests
```

## What gets deleted

- Files and folders from **Disk**, **Unused files** and the folders of **Auto
  clean** go to the Recycle Bin. Empty it to free the space.
- **Delete for good** in the menu of a file skips the Recycle Bin.
- Caches are deleted for good. Files used in the last 24 hours are kept.
- Cookies and history of a browser are deleted whole, also recent ones. Close
  the browser first.
- Emptying the Recycle Bin deletes everything in it, on all drives.
- Drives, Windows, Program Files and your whole user folder are refused.

## Code

| | |
|---|---|
| `main.go` | starts the window, or cleans without one when run with `--clean` |
| `internal/disk` | scans folders into a tree, finds unused files |
| `internal/treemap` | places and draws the tiles of the map |
| `internal/cleaner` | clears caches and the Recycle Bin, runs the automatic cleaning |
| `internal/schedule` | has the system start the cleaner on time |
| `internal/platform` | what differs between operating systems, a folder for each |
| `internal/config` | the settings, in `%AppData%\Gile\config.json` |
| `internal/view` | the window, a file for each tab |

The icon of the app is `resources/icon.png`.

### Adding to it

- A browser: a line in `internal/platform/windows/browsers.go`.
- A cache: an entry in `internal/platform/windows/caches.go`.
- A file type for the colors of the map: `internal/treemap/kind.go`.
- Support for Linux: methods in `internal/platform/linux`. `platform.go` lists
  what a system has to offer. The app already builds for Linux, with
  `internal/platform/portable` for what Go offers everywhere: it scans folders
  and moves files to the trash, but does not know the drives, the caches and the
  scheduler there yet.
