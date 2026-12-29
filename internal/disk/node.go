package disk

import (
	"fmt"
	"path/filepath"
	"slices"
)

// Node is a file or a folder of a tree. The zero Node stands for none.
type Node struct {
	tree   *Tree
	number uint32
}

func (n Node) data() *node {
	return &n.tree.nodes[n.number]
}

func (n Node) folder() *folder {
	return &n.tree.folders[n.data().folder]
}

func (n Node) IsNone() bool {
	return n.tree == nil
}

func (n Node) IsRoot() bool {
	return n.number == 0
}

func (n Node) IsDir() bool {
	return n.data().folder != 0
}

// Name is the full path for the root, and the base name for the others.
func (n Node) Name() string {
	if n.IsRoot() {
		return n.tree.path
	}

	return string(n.nameBytes())
}

func (n Node) nameBytes() []byte {
	return n.tree.names.get(n.data().name)
}

func (n Node) Path() string {
	if n.IsRoot() {
		return n.tree.path
	}

	return filepath.Join(n.Parent().Path(), n.Name())
}

// Parent returns the root for the root itself.
func (n Node) Parent() Node {
	return Node{tree: n.tree, number: n.data().parent}
}

// Children returns what is in a folder, the largest first.
func (n Node) Children() []Node {
	if !n.IsDir() {
		return nil
	}

	numbers := n.tree.childrenOf(n.folder())
	children := make([]Node, len(numbers))

	for i, number := range numbers {
		children[i] = Node{tree: n.tree, number: number}
	}

	return children
}

// Size of a folder is that of everything inside it.
func (n Node) Size() int64 {
	return n.data().size
}

// Files returns how many files are inside a folder, and 1 for a file.
func (n Node) Files() int {
	if !n.IsDir() {
		return 1
	}

	return int(n.folder().files)
}

// LastUsed is a Unix time. Of a folder, it is that of its most recently used
// file.
func (n Node) LastUsed() int64 {
	return int64(n.data().lastUsed)
}

// IsUnused reports whether the last MarkUnused found the file.
func (n Node) IsUnused() bool {
	return n.tree.unused != nil && n.tree.unused[n.number]
}

func (n Node) Share() float64 {
	if n.IsRoot() {
		return 1
	}

	total := n.Parent().Size()
	if total == 0 {
		return 0
	}

	return float64(n.Size()) / float64(total)
}

// Remove takes the node out of the tree, and its size out of the folders above.
// It does nothing for the root, or for a node that was already removed.
func (n Node) Remove() {
	if n.IsRoot() {
		return
	}

	inside := n.Parent().folder()
	siblings := n.tree.childrenOf(inside)

	index := slices.Index(siblings, n.number)
	if index < 0 {
		return
	}

	copy(siblings[index:], siblings[index+1:])
	inside.count--

	for above := n; !above.IsRoot(); {
		above = above.Parent()
		above.data().size -= n.Size()
		above.folder().files -= uint32(n.Files())

		n.tree.sortBySize(n.tree.childrenOf(above.folder()))
	}
}

// FormatSize writes a number of bytes for people, as "1.5 GB".
func FormatSize(bytes int64) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d B", bytes)
	}

	units := []string{"KB", "MB", "GB", "TB"}
	size := float64(bytes) / 1024
	unit := 0

	for size >= 1024 && unit < len(units)-1 {
		size /= 1024
		unit++
	}

	return fmt.Sprintf("%.1f %s", size, units[unit])
}
