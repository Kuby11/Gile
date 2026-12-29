package disk

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"hash/maphash"
	"slices"
	"sync"
	"time"
)

// Tree is a scanned folder with everything inside it.
//
// A drive holds millions of files, so the tree keeps them in a few long lists
// and refers to them by number. A separate object for each file, linked with
// pointers, takes three times the memory.
type Tree struct {
	path string // of the root, which is the first node

	nodes   []node
	folders []folder
	names   nameList
	unused  []bool // for each node, set by MarkUnused

	// order has the numbers of the nodes. The children of a folder are next to
	// each other in it, and sorting them moves only these numbers.
	order []uint32

	mutex sync.Mutex // for Add
}

type node struct {
	size     int64
	lastUsed uint32 // as Unix time
	name     uint32 // where it is in names
	parent   uint32
	folder   uint32 // where it is in folders, 0 for a file
}

type folder struct {
	first uint32 // child, in order
	count uint32 // of children
	files uint32 // with those in subfolders
}

// Entry is a file or folder to add to a tree.
type Entry struct {
	Name     string
	IsDir    bool
	Size     int64
	LastUsed time.Time
}

func NewTree(path string) *Tree {
	return &Tree{
		path:    path,
		nodes:   []node{{folder: 1}},
		folders: []folder{{}, {}}, // the first is not used: 0 stands for a file
		order:   []uint32{0},
	}
}

func (t *Tree) Root() Node {
	return Node{tree: t}
}

// Add puts all the children in a folder, and returns them in the same order.
// Call AddUp after the last folder. It is safe to add to several folders at the
// same time.
func (t *Tree) Add(parent Node, children []Entry) []Node {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	added := make([]Node, len(children))
	first := uint32(len(t.nodes))

	for i, child := range children {
		number := uint32(len(t.nodes))
		added[i] = Node{tree: t, number: number}

		newNode := node{
			size:     child.Size,
			lastUsed: uint32(max(child.LastUsed.Unix(), 0)),
			name:     t.names.add(child.Name),
			parent:   parent.number,
		}

		if child.IsDir {
			newNode.folder = uint32(len(t.folders))
			t.folders = append(t.folders, folder{})
		}

		t.nodes = append(t.nodes, newNode)
		t.order = append(t.order, number)
	}

	inside := parent.folder()
	inside.first = first
	inside.count = uint32(len(children))

	return added
}

// AddUp fills in the totals of all folders, and sorts what is in them by size.
func (t *Tree) AddUp() {
	t.shrink()

	// Children come after their folder, so going backwards completes a folder
	// before it is added to the one above.
	for number := len(t.nodes) - 1; number > 0; number-- {
		child := Node{tree: t, number: uint32(number)}
		parent := child.Parent()

		parent.data().size += child.Size()
		parent.data().lastUsed = max(parent.data().lastUsed, child.data().lastUsed)
		parent.folder().files += uint32(child.Files())
	}

	for i := range t.folders {
		t.sortBySize(t.childrenOf(&t.folders[i]))
	}
}

// shrink drops the room that the lists keep for growing.
func (t *Tree) shrink() {
	t.nodes = slices.Clone(t.nodes)
	t.folders = slices.Clone(t.folders)
	t.order = slices.Clone(t.order)
	t.names = nameList{text: slices.Clone(t.names.text)}
}

func (t *Tree) childrenOf(f *folder) []uint32 {
	return t.order[f.first : f.first+f.count]
}

func (t *Tree) sortBySize(numbers []uint32) {
	slices.SortFunc(numbers, func(a, b uint32) int {
		return compareSize(Node{tree: t, number: a}, Node{tree: t, number: b})
	})
}

// compareSize puts the largest first, and equal sizes in order of name.
func compareSize(a, b Node) int {
	if bySize := cmp.Compare(b.Size(), a.Size()); bySize != 0 {
		return bySize
	}

	return bytes.Compare(a.nameBytes(), b.nameBytes())
}

// nameList keeps names one after another, each with its length before it. Many
// files share a name, such as index.js, and it keeps such a name only once.
type nameList struct {
	text  []byte
	known map[uint64]uint32 // from the hash of a name to its place
}

const lengthSize = 2 // bytes. No system has names longer than 64 KB

var nameSeed = maphash.MakeSeed()

// add returns the place of the name, for get.
func (l *nameList) add(name string) uint32 {
	hash := maphash.String(nameSeed, name)

	place, ok := l.known[hash]
	if ok && string(l.get(place)) == name {
		return place
	}

	if l.known == nil {
		l.known = map[uint64]uint32{}
	}

	place = uint32(len(l.text))
	l.known[hash] = place
	l.text = binary.LittleEndian.AppendUint16(l.text, uint16(len(name)))
	l.text = append(l.text, name...)

	return place
}

// get returns the name without copying it, so do not change the bytes.
func (l *nameList) get(place uint32) []byte {
	start := place + lengthSize
	length := binary.LittleEndian.Uint16(l.text[place:])

	return l.text[start : start+uint32(length)]
}
