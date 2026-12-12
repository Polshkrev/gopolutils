package fayl

import (
	"fmt"
	"io/fs"
	"os"

	"github.com/Polshkrev/gopolutils"
	"github.com/Polshkrev/gopolutils/collections/safe"
)

// Representation of the different finite types of files.
type EntryType gopolutils.StringEnum

const (
	NoneType      EntryType = "None"      // A sentinel entry type.
	DirectoryType EntryType = "Directory" // A directory entry type.
	FileType      EntryType = "File"      // A file entry type.
)

// Representation of a file on the filesystem.
type Entry struct {
	path    *Path
	kind    EntryType
	content safe.Collection[byte]
}

// Construct a new file entry based on a given [Path]. The path and therefore corresponding entry may be ephemeral.
// Returns a pointer to a new entry with a given [Path].
func NewEntry(path *Path) *Entry {
	return NewEntryAs(FileType, path)
}

// Construct a new entry based on a given [EntryType] and [Path]. The path and therefore corresponding entry may be ephemeral.
// Returns a pointer to a new [Entry] with a given [EntryType] and [Path].
func NewEntryAs(entryType EntryType, path *Path) *Entry {
	var entry *Entry = new(Entry)
	entry.path = path
	entry.kind = entryType
	entry.content = safe.NewArray[byte]()
	return entry
}

// Obtain the [Path] location of the file entry.
// Returns a mutable pointer to the internal path location of the file entry.
func (entry Entry) Path() *Path {
	return entry.path
}

// Obtain the type of the file entry.
// Returns the [EntryType] of the file entry.
func (entry Entry) Type() EntryType {
	return entry.kind
}

// Obtain the contents of the file.
// This method does not open a file.
// Returns the byte content stored in the file entry.
func (entry Entry) Content() safe.Collection[byte] {
	return entry.content
}

// Set the path of the file entry.
func (entry *Entry) SetPath(path *Path) {
	entry.path = path
}

// Set the type of the file entry.
func (entry *Entry) SetType(kind EntryType) {
	entry.kind = kind
}

// Set the content of the file entry.
func (entry *Entry) SetContent(content safe.Collection[byte]) {
	entry.content = content
}

// Determine if the entry is of a given type.
// Returns true if the entry is of the given type, else false.
func (entry Entry) Is(kind EntryType) bool {
	return entry.kind == kind
}

// Read a file on the filesystem into the internal content of the entry.
// If the entry does not exist on the filesystem, a [gopolutils.FileNotFoundError] is returned.
func (entry *Entry) Read() *gopolutils.Exception {
	if !entry.Path().Exists() {
		return gopolutils.NewNamedException(gopolutils.FileNotFoundError, "File '%s' can not be found.", entry.Path())
	} else if !entry.Is(FileType) {
		return gopolutils.NewNamedException(gopolutils.OSError, "Entry '%s' is not a file.", entry.Path())
	}
	var raw []byte
	var except *gopolutils.Exception
	raw, except = Read(entry.Path())
	if except != nil {
		return except
	}
	var content safe.Collection[byte] = entry.Content()
	var i int
	for i = range raw {
		content.Append(raw[i])
	}
	return nil
}

// Generic dispatch creation method.
// If the entry already exists on the filesystem, a [gopolutils.FileExistsError] is returned.
// If the entry can not be created, an [gopolutils.IOError] is returned.
func (entry Entry) Create() *gopolutils.Exception {
	if entry.Path().Exists() {
		return gopolutils.NewNamedException(gopolutils.FileExistsError, "File '%s' already exists.", entry.Path().String())
	}
	switch entry.Type() {
	case DirectoryType:
		return entry.MakeDirectory()
	default:
		return entry.Touch()
	}
}

// Concurrently create a file on the filesystem.
func concurrentTouch(path string, resultChannel chan<- *os.File, errorChannel chan<- error) {
	var result *os.File
	var createError error
	result, createError = os.Create(path)
	resultChannel <- result
	errorChannel <- createError
	defer close(resultChannel)
	defer close(errorChannel)
}

// Create a file on the filesystem.
// If the entry already exists, a [gopolutils.FileExistsError] is returned.
// If the entry is not a file, an [gopolutils.IsADirectoryError] is returned.
// If the file can not be created, an [gopolutils.IOError] is returned.
func (entry Entry) Touch() *gopolutils.Exception {
	if entry.Path().Exists() {
		return gopolutils.NewNamedException(gopolutils.FileExistsError, "File '%s' already exists.", entry.Path())
	} else if !entry.Is(FileType) {
		return gopolutils.NewNamedException(gopolutils.IsADirectoryError, "Entry '%s' is not a file.", entry.Path())
	}
	var resultChannel chan *os.File = make(chan *os.File, 1)
	var errorChannel chan error = make(chan error, 1)
	go concurrentTouch(entry.Path().String(), resultChannel, errorChannel)
	var result *os.File = <-resultChannel
	var touchError error = <-errorChannel
	defer result.Close()
	if touchError != nil {
		return gopolutils.NewNamedException(gopolutils.IOError, "%s", touchError.Error())
	}
	return nil
}

// Concurrently create a directory on the filesystem.
func concurrentMakeDirectory(path string, errorChannel chan<- error) {
	errorChannel <- os.MkdirAll(path, 0755)
	defer close(errorChannel)
}

// Create a directory on the filesystem.
// If the entry already exists on the filesystem, a [gopolutils.FileExistsError] is returned.
// If the directory can not be created, an [gopolutils.IOError] is returned.
func (entry Entry) MakeDirectory() *gopolutils.Exception {
	if entry.Path().Exists() {
		return gopolutils.NewNamedException(gopolutils.FileExistsError, "Directory '%s' already exists.", entry.Path())
	} else if !entry.Is(DirectoryType) {
		return gopolutils.NewNamedException(gopolutils.NotADirectoryError, "Entry '%s' is not a directory.", entry.Path())
	}
	var errorChannel chan error = make(chan error, 1)
	go concurrentMakeDirectory(entry.Path().String(), errorChannel)
	var makeDirectoryError error = <-errorChannel
	if makeDirectoryError != nil {
		return gopolutils.NewNamedException(gopolutils.IOError, "%s", makeDirectoryError.Error())
	}
	return nil
}

// Obtain the content based of the given entry.
// Returns the result of reading the given entry if it exists and is empty, else simply the slice of the entry's content.
func assignContent(entry Entry) []byte {
	if entry.Content().IsEmpty() {
		return gopolutils.Must(Read(entry.Path()))
	} else {
		return entry.content.Collect()
	}
}

// Create the given entry if it doesn't exist.
func createIfDoesntExist(entry Entry) {
	if entry.Path().Exists() {
		return
	}
	var except *gopolutils.Exception = entry.Create()
	if except != nil {
		panic(except)
	}
}

// Copy an entry into a given destination.
// After the copy has been completed on the filesystem, the given internal content of the destination entry is set to the internal content of the original entry.
// If the destination entry does not initially exist and subsequently can not be created, an [gopolutils.IOError] is returned.
func (entry Entry) Copy(destination *Entry) *gopolutils.Exception {
	createIfDoesntExist(entry)
	createIfDoesntExist(*destination)
	if !destination.Is(FileType) {
		return nil
	}
	var content []byte = assignContent(entry)
	var except *gopolutils.Exception = Write(destination.Path(), content)
	if except != nil {
		return except
	}
	destination.SetContent(entry.Content())
	return nil
}

// Concurrently remove a file on the filesystem.
func concurrentRemoveFile(path string, errorChannel chan<- error) {
	errorChannel <- os.Remove(path)
	defer close(errorChannel)
}

// Remove a file on the filesystem.
// If the entry does not exist, a [gopolutils.FileNotFoundError] is returned.
// If the entry is not a file, an [gopolutils.IsADirectoryError] is returned.
// If the file can not be removed, an [gopolutils.IOError] is returned.
func (entry Entry) RemoveFile() *gopolutils.Exception {
	if !entry.Path().Exists() {
		return gopolutils.NewNamedException(gopolutils.FileNotFoundError, "File '%s' can not be found.", entry.Path())
	} else if !entry.Is(FileType) {
		return gopolutils.NewNamedException(gopolutils.IsADirectoryError, "Entry '%s' is not a file.", entry.Path())
	}
	var errorChannel chan error = make(chan error, 1)
	go concurrentRemoveFile(entry.Path().String(), errorChannel)
	var removeFileError error = <-errorChannel
	if removeFileError != nil {
		return gopolutils.NewNamedException(gopolutils.IOError, "%s", removeFileError.Error())
	}
	return nil
}

// Concurrently remove a directory.
func concurrentRemoveDirectory(path string, errorChannel chan<- error) {
	errorChannel <- os.RemoveAll(path)
	defer close(errorChannel)
}

// Remove a directory on the filesystem.
// If the entry does not exist on the filesystem, a [gopolutils.FileNotFoundError] is returned.
// If the directory is not a directory, a [gopolutils.NotADirectoryError] is returned.
// If the directory can not be removed, an [gopolutils.IOError] is returned.
func (entry Entry) RemoveDirectory() *gopolutils.Exception {
	if !entry.Path().Exists() {
		return gopolutils.NewNamedException(gopolutils.FileNotFoundError, "Directory '%s' does not exist.", entry.Path())
	} else if !entry.Is(DirectoryType) {
		return gopolutils.NewNamedException(gopolutils.NotADirectoryError, "Entry '%s' is not a directory.", entry.Path())
	}
	var errorChannel chan error = make(chan error, 1)
	go concurrentRemoveDirectory(entry.Path().String(), errorChannel)
	var removeDirectoryError error = <-errorChannel
	if removeDirectoryError != nil {
		return gopolutils.NewNamedException(gopolutils.IOError, "%s", removeDirectoryError.Error())
	}
	return nil
}

// Assign the type of a file on the filesystem.
// Returns an [EntryType] obtained through [os.Stat].
// If the [os.FileInfo] of the given path can not be obtained, an [gopolutils.IOError] is returned with a nil result.
func assignType(path string) (EntryType, *gopolutils.Exception) {
	var info os.FileInfo
	var infoError error
	info, infoError = os.Stat(path)
	if infoError != nil {
		return NoneType, gopolutils.NewNamedException(gopolutils.IOError, "%s", infoError.Error())
	}
	var entryMode fs.FileMode = info.Mode()
	var entryType fs.FileMode = entryMode.Type()
	switch {
	case entryType.IsDir():
		return DirectoryType, nil
	case entryType.IsRegular():
		return FileType, nil
	default:
		return NoneType, nil
	}
}

// Generic dispatch removal method.
// If the entry does not exist on the filesystem, a [gopolutils.FileNotFoundError] is returned.
// If the [os.FileInfo] of the entry can not be obtained, an [gopolutils.IOError] is returned.
// If the entry is a file and the file can not be removed, an [gopolutils.IOError] is returned.
// If the entry is a directory and the directory can not be removed, an [gopolutils.IOError] is returned.
func (entry Entry) Remove() *gopolutils.Exception {
	if !entry.Path().Exists() {
		return gopolutils.NewNamedException(gopolutils.FileNotFoundError, "Directory '%s' can not be found.", entry.Path())
	}
	var entryType EntryType = entry.Type()
	if entryType == NoneType {
		var except *gopolutils.Exception
		entryType, except = assignType(entry.Path().String())
		if except != nil {
			return except
		}
	}
	switch entryType {
	case DirectoryType:
		return entry.RemoveDirectory()
	default:
		return entry.RemoveFile()
	}
}

// Concurrently open a file.
func openConcurrent(path string, handleChannel chan<- *os.File, exceptionChannel chan<- *gopolutils.Exception) {
	defer close(handleChannel)
	defer close(exceptionChannel)
	var openFile *os.File
	var openError error
	openFile, openError = os.Open(path)
	if openError != nil {
		handleChannel <- nil
		exceptionChannel <- gopolutils.NewNamedException(gopolutils.OSError, "%s", openError.Error())
		return
	}
	handleChannel <- openFile
	exceptionChannel <- nil
}

// Obtain a handle to a file from a given path.
// Returns a handle to the open file of the given path.
// If the handle can not be obtained, an [gopolutils.OSError] is returned.
func (entry Entry) Handle() (*os.File, *gopolutils.Exception) {
	var handleChannel chan *os.File = make(chan *os.File, 1)
	var exceptionChannel chan *gopolutils.Exception = make(chan *gopolutils.Exception, 1)
	go openConcurrent(entry.Path().String(), handleChannel, exceptionChannel)
	var handle *os.File = <-handleChannel
	var except *gopolutils.Exception = <-exceptionChannel
	return handle, except
}

// Obtain the size of the entry.
// Returns a [gopolutils.Size] of the entry.
func (entry Entry) Size() gopolutils.Size {
	return entry.content.Size()
}

// Obtain the byte size of the entry.
// Returns a [Size] of the entry.
// If [os.Stat] fails, the method panics.
func (entry Entry) ByteSize() Size {
	if !entry.Path().Exists() {
		return *SizeFromBytes(entry.content.Size())
	}
	var info os.FileInfo
	var statError error
	info, statError = os.Stat(entry.Path().String())
	if statError != nil {
		panic(gopolutils.NewNamedException(gopolutils.IOError, "%s", statError.Error()))
	}
	return *SizeFromBytes(gopolutils.Size(info.Size()))
}

// Determine if the entry is empty.
// Returns true if the internal content of the entry is empty, else false.
func (entry Entry) IsEmpty() bool {
	return entry.content.IsEmpty()
}

// Represent an entry as a string.
// Returns a string representation of the entry.
func (entry Entry) String() string {
	return fmt.Sprintf("%s - %s", entry.Path(), entry.Type())
}
