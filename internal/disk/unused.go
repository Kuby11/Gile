package disk

import (
	"path/filepath"
	"slices"
	"strings"
	"time"

	"gile/internal/platform/current"
)

// MarkUnused marks the files that were last used before the given time and are at
// least minSize bytes, and takes away earlier marks. It returns the files, the
// largest first.
//
// It leaves out the folders of the system and of installed programs, whose
// files are needed however old they are.
func MarkUnused(tree *Tree, before time.Time, minSize int64) []Node {
	tree.unused = make([]bool, len(tree.nodes))

	if InProgramFolder(tree.path) {
		return nil
	}

	var unused []Node

	limit := before.Unix()

	var visit func(folder Node)

	visit = func(folder Node) {
		for _, number := range tree.childrenOf(folder.folder()) {
			child := Node{tree: tree, number: number}

			if child.IsDir() {
				if !isProgramFolder(child.Name()) {
					visit(child)
				}

				continue
			}

			isOld := child.LastUsed() < limit
			isLarge := child.Size() >= minSize

			if isOld && isLarge && !isProgramFile(child.Name()) {
				tree.unused[child.number] = true
				unused = append(unused, child)
			}
		}
	}

	visit(tree.Root())
	slices.SortFunc(unused, compareSize)

	return unused
}

func InProgramFolder(path string) bool {
	names := strings.Split(path, separator)

	return slices.ContainsFunc(names, isProgramFolder)
}

var programFolders = slices.Concat(
	current.System().SystemNames(),
	current.System().ProgramFolders(),
)

func isProgramFolder(name string) bool {
	// Tools and systems keep such folders for themselves, as .git or $Recycle.Bin.
	if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "$") {
		return true
	}

	return slices.Contains(programFolders, strings.ToLower(name))
}

func isProgramFile(name string) bool {
	extensions := []string{".dll", ".sys", ".so", ".dylib"}

	return slices.Contains(extensions, strings.ToLower(filepath.Ext(name)))
}
