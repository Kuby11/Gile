package disk

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"gile/internal/platform/current"
)

// Progress counts what a running scan has seen. It is safe to read while the
// scan runs.
type Progress struct {
	Files   atomic.Int64
	Bytes   atomic.Int64
	Skipped atomic.Int64 // folders that could not be read, usually for lack of rights
}

// Scan reads the folder at path and everything inside it. It returns the error
// of ctx when it is canceled.
func Scan(ctx context.Context, path string, progress *Progress) (*Tree, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	if err := checkReadable(path); err != nil {
		return nil, err
	}

	tree := NewTree(path)
	queue := newFolderQueue(folderToRead{node: tree.Root(), path: path})

	// Reading a folder is mostly waiting for the disk, so more workers than
	// processors help. Their number is fixed: a goroutine for each folder would
	// take hundreds of megabytes on a full drive.
	var workers sync.WaitGroup
	for range 4 * runtime.NumCPU() {
		workers.Go(func() { readFolders(ctx, tree, queue, progress) })
	}

	workers.Wait()

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	tree.AddUp()

	return tree, nil
}

// checkReadable returns an error for a folder that is missing or cannot be
// read, which would otherwise look like an empty one.
func checkReadable(path string) error {
	folder, err := os.Open(path)
	if err != nil {
		return err
	}

	return folder.Close()
}

func readFolders(ctx context.Context, tree *Tree, queue *folderQueue, progress *Progress) {
	for {
		folder, ok := queue.next()
		if !ok {
			return
		}

		var subfolders []folderToRead
		if ctx.Err() == nil {
			subfolders = readFolder(tree, folder, progress)
		}

		queue.finish(subfolders)
	}
}

func readFolder(tree *Tree, folder folderToRead, progress *Progress) []folderToRead {
	files, err := os.ReadDir(folder.path)
	if err != nil {
		progress.Skipped.Add(1)
	}

	system := current.System()
	children := make([]Entry, 0, len(files))

	for _, file := range files {
		info, err := file.Info()
		if err != nil {
			continue // deleted since the folder was read
		}

		// Links lead to files that are counted where they really are.
		if system.IsLink(info) {
			continue
		}

		if file.IsDir() {
			children = append(children, Entry{Name: file.Name(), IsDir: true})

			continue
		}

		child := Entry{
			Name:     file.Name(),
			Size:     system.SizeOnDisk(info),
			LastUsed: LastUsed(info),
		}

		children = append(children, child)

		progress.Files.Add(1)
		progress.Bytes.Add(child.Size)
	}

	var subfolders []folderToRead

	for i, node := range tree.Add(folder.node, children) {
		if children[i].IsDir {
			path := filepath.Join(folder.path, children[i].Name)
			subfolders = append(subfolders, folderToRead{node: node, path: path})
		}
	}

	return subfolders
}

// LastUsed returns when a file was last used, as far as the system knows. Some
// programs write dates in the future: those count as now.
func LastUsed(info fs.FileInfo) time.Time {
	used, now := current.System().LastUsed(info), time.Now()
	if used.After(now) {
		return now
	}

	return used
}
