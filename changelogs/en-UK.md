# Changelog
## v1.46.0 - 2026-12-14
`Added`
- `fayl`
    - Added the `NewEntryAs` constructor to replace the `NewEntry(...).SetType(...)` idiom.
    - Added the new `NoneType` to entry to denote an `unknown` entry type.

`Removed`
- `fayl`
    - Removed `concurrency` from the `archive` module.

`Fixed`
- `fayl`
    - The `byte` size of the `directory` is now calculated `correctly`.
## v1.45.0 - 2026-12-07
`Added`
- `collections`
    - Added the `String` method for the `Array` type.
    - Added the `String` method for the `Map` type.
    - Added the `String` method for the `Stack` type.
    - Added the `String` method for the `Queue` type.
    - Added the `String` method for the `Pair` type.
## v1.44.0 - 2026-11-02
`Added`
- `collections`
    - Added the `DoublyLinkedList` type.
    - Added the `Deque` type.
    - Added the `Node` type.
    - Added the `Head` method to the `LinkedList` type.
    - Added the `Iterator` method to the `LinkedList` type.
- `tests`
    - Added `DoublyLinkedList` tests.
    - Added `Deque` tests.
    - Added `Node` tests.

`Changed`
- `collections`
    - `Node` has been renamed to `SingleNode`.
- `documentation`
    - All documentation &mdash; in both russian and english &mdash; have been updated.
## v1.43.0 - 2026-09-30: The Linked List Update
`Added`
- `collections`
    - Added the `Into` interface.
    - Added the `From` interface.
    - Added the `Node` type.
    - Added the `LinkedList` type.
- `events`
    - Added the `Manager` getter.
    - Added the `SetManager` setter.
    - Added the `Events` getter.
- `tests`
    - `table`
        - Added all `field` tests.

`Changed`
- `collections`
    - `iterator`
        - The `From` constructor has been renamed `IteratorFrom`.
- `Docs`
    - All diagrams &mdash; in both russian and english &mdash; have been updated.
## v1.42.0 - 2026-09-23
For future changes, refer to [TODO.md](../TODO.md).

`Added`
- `tests`
    - `fayl`
        - Added all `directory` tests.
        - Added all `entry` tests.
        - Added all `path` tests.
        - Added all `write` tests.
        - Added all `read` tests.
        - Added all `size` tests.
        - Added all `os` tests.
    - `events`
        - Added all `events` tests.
    - `table`
        - Added all `connect` tests.

`Changed`
- `collections`
    - `pair`
        - The `First` and `Second` getter methods no longer return a pointer.
        - The `Swap` method now no longer allocates a new temporary swap variable, which is now more idiomatic.
        - The `Items` method now correctly accepts a pointer reciever to fix the method being &mdash; unintentionally &mdash; a non-mutable method.
    - `set`
        - The `From` implementation now accepts a [View](/docs/en-UK/collections/view.md) instead of a [Collection](/docs/en-UK/collections/collection.md)
- `fayl`
    - `path`
        - The `PathFrom` constructor now calls the `NewPath` constustor if an empty string is passed as an argument.
    - `entry`
        - The `Copy` method has been rewritten to ensure defined behaviour.
    - `directory`
        - The `Copy` method has been rewritten to ensure defined behaviour.
- `tests`
    - `collections`
        - Rewrote all `collections` tests.

`Fixed`
- `collections`
    - `map`
        - The `Update` method now correctly accepts a pointer reciever to fix the method being &mdash; unintentionally &mdash; a non-mutable method.
    - `iter`
        - The `Reverse` function has been rewritten to fix an underflow bug.
    - `array`
        - The `At` method now correctly checks if the given index is less than `or equal` to the array's size.
        - The `Update` method now correctly checks if the given index is less than `or equal` to the array's size.
        - The `Remove` method now correctly checks if the given index is less than `or equal` to the array's size.
    - `queue`
        - The `At` method now correctly checks if the given index is less than `or equal` to the queue's size.
        - The `Update` method now correctly checks if the given index is less than `or equal` to the queue's size.
        - The `Remove` method now correctly checks if the given index is less than `or equal` to the queue's size.
    - `stack`
        - The `At` method now correctly checks if the given index is less than `or equal` to the stack's size.
        - The `Update` method now correctly checks if the given index is less than `or equal` to the stack's size.
        - The `Remove` method now correctly checks if the given index is less than `or equal` to the stack's size.
    - `set`
        - The underflow and format logic errors have been fixed.
        - The `Remove` method now correctly checks if the given index is less than `or equal` to the set's size.
## v1.41.0 - 2026-08-03
`Added`
- Added `None` type.
- Added `Callback` type.

`Changed`
- The private `output_count` variable is now apart of the `Logger` structure for better testability.
- `Logger.Log` now checks for a `nil` output.
- `Logge.Close` now correctly check for nil outputs.
- `tests`
    - Rewrote all main package tests.
## v1.40.1 - 2026-07-20
`Changed`
- `events`
    - `Post` now needs to be called with specific data for the event.
## v1.40.0 - 2026-07-19: The Event Update
`Added`
- `events`
    - Added `EventType` enum.
    - Added `Event` type.
    - Added `EventManager` type.
    - Added `Subscribe` function.
    - Added `Post` function.
- `collections`
    - Added `Iterable` interface.
    - `array`
        - Added `Iterator` method.
    - `map`
        - Added `Iterator` method.
    - `queue`
        - Added `Iterator` method.
    - `stack`
        - Added `Iterator` method.
    - `set`
        - Added `Iterator` method.
- `safe`
    - `array`
        - Added `Iterator` method.
    - `map`
        - Added `Iterator` method.
    - `queue`
        - Added `Iterator` method.
    - `stack`
        - Added `Iterator` method.
    - `set`
        - Added `Iterator` method.
- `docs`
    - Added `event` documentation.

`Changed`
- `safe`
    - `map`
        - The `Collect` method now returns a `safe.Pair` instead of a `collections.Pair`.
## v1.39.0 - 2026-07-17
`Added`
- `fayl`
    - `Path`
        - Added the `Home` constructor.
        - Added the `Cache` constructor.
## v1.38.0 - 2026-07-17
`Added`
- `fayl`
    - `Path`
        - Added the `Configuration` constructor.
## v1.37.0 - 2026-07-17
`Added`
- `fayl`
    - `entry`
        - Added `Handle` method.
    - `os`
        - Added `CurrentOperatingSystem` function.
## v1.36.0 - 2026-07-13: The Table Update
`Added`
- Added `Logf` method to `Logger`.
- Table
    - Added the table module.
## v1.35.0 - 2026-03-22
`Added`
- Added `Number` interface.

`Changed`
- `LoggingLevel` now implements golang's [Stringer](https://pkg.go.dev/fmt#Stringer) interface.
- `ByteSizeToString` has been renamed to simply `String`.
- `Version.ToString` has been renamed to `Version.String`.
## v1.34.0 - 2026-03-22
`Added`
- `collections`
    - Added `Sum` iterator.

`Changed`
- `collections`
    - `Set.ToString` has been renamed to `Set.String`.
## v1.33.0 - 2026-03-22
`Added`
- `fayl`
    - Added `Size` type.
    - Added `Entry.Read`.
    - Added `Entry.ByteSize`.
    - Added `Directory.ByteSize`.
## v1.32.0 - 2026-03-22
`Added`
- `collections`
    - Added `Pair.SetFirst`.
    - Added `Pair.SetSecond`
    - Added `Pair.Set`.

`Changed`
- `fayl`
    - The `OS` enum has been renamed to `OperatingSystem`.
    - `Path.ToString` has been renamed to `String` to implement golang's [Stringer](https://pkg.go.dev/fmt#Stringer) interface.

`Removed`
- `fayl`
    - `SuffixCount` has been removed as it was not fundemental to the architecture.
## v1.31.0 - 2026-03-13
`Added`
- Added `ByteSize` enum.
- Added `ByteSizeToString` function.
- `fayl`
    - Added `Path.Join`.
    - Added `Path.JoinAs`.
## v1.30.0 - 2026-03-11: The Async Iterator Update
`Added`
- Added `async` module.
- `collections`
    - `iter`
        - Added `Iterator` type.
## v1.29.3 - 2026-03-11
`Fixed`
- `fayl`
    - Some logic bugs in in `archive.go` have been fixed.
## v1.29.2 - 2026-03-06
`Fixed`
- `fayl`
    - In the private function `getRelative`, the absolute check was flipped and therefore wrong which has been fixed.
## v1.29.1 - 2026-03-06
`Changed`
- `fayl`
    - Instead of returning an `gopolutils.Exception`, `Path.Suffix` now just returns a `None` `Suffix` when encountering a directory or `Path` without an extension.

`Fixed`
- `fayl`
    - Fixed logic bugs in `archive.go`.
## v1.29.0 - 2026-03-06
`Added`
- `safe`
    - Added `Lockable` interface.
    - Added `Unlockable` interface.
    - Added new `Pair` type.
    - Added documentation comment for the `Mapping` interface.
## v1.28.0 - 2026-03-04: The Archive Update
`Added`
- `fayl`
    - Added `Extract` function.
    - Added `Archive` function.
    - Added `TarFolder` function.
    - Added `Untar` function
    - Added `Unzip` function.
    - Added `ZipFolder` function.
## v1.27.0 - 2026-03-04
`Added`
- `fayl`
    - Added `Gzip` function.
    - Added `Gunzip` function.
## v1.26.4 - 2026-02-24
`Fixed`
- `fayl`
    - `Directory.ToString` now uses newlines.
## v1.26.3 - 2026-02-24
`Fixed`
- `fayl`
    Some logic bugs in `Directory.Read` have been fixed.
## v1.26.2 - 2026-02-24
`Fixed`
- `fayl`
    Some logic bugs in `Directory.Read` have been fixed.
## v1.26.1 - 2026-02-24
`Changed`
- `fayl`
    - `Directory.Read` is now concurrent.
## v1.26.0 - 2026-02-21
`Added`
- `fayl`
    - Added a new `Directory` type.
    - Added `Entry.ToString` method.

`Changed`
- `fayl`
    - The `EntryType` `Directory` has been renamed to `DirectoryType`.
    - The `EntryType` `File` has been renamed to `FileType`.
    - The constructor `PathFromParts` no longer uses the absolute path.
- `Exception`
    - Each constructor now uses a format parametre and variadic arguments to reduce the use of `fmt.Sprintf`.
## v1.25.0 - 2026-02-11
`Changed`
- Updated `goserialize` dependency to its latest version.
- `fayl`
    - `Entry.Read` has been renamed to `Content`.
    - `Entry` now internally uses a `safe.Collection` of bytes as its internal content.
    - Instead of returning a slice of bytes, `Entry.Content` now returns a `safe.Collection` of bytes.
    - Instead of taking in a slice of bytes as a parametre, `Entry.SetContent` now takes in a `safe.Collection` of bytes.
    - Due to a logic bug in the previous version, `Entry.Create` now fails if the entry already exists, instead of if it doesn't exist.
    - `Entry.Create` now uses a `Path.Suffix` to determine the type due to its possible ephemeralness.
    - All global suffix maps now use `sync.RWMutex`.

`Removed`
- `fayl`
    - `Entry.Write` has been removed.
## v1.24.0 - 2026-02-11: The Safe Update
`Added`
- Added new `collections/safe` package.
- `safe`
    - Added new `Collection` interface.
    - Added new `Mapping` interface.

`Changed`
- `collections`
    - All concurrent collections have been moved to the new `collections/safe` package.
- `Docs`
    - All documentation &mdash; in both russian and english &mdash; for the concurrent collections have been moved to the new `collections/safe` documentation folder.
    - All diagrams &mdash; in both russian and english &mdash; have been updated.
    - `fayl`
        - Added documentation for the `Entry` type.

`Removed`
- `collections`
    - Removed `SafeSet` constructor for the `Set` type.
## v1.23.0 - 2026-02-07: The Entry Update
`Added`
- Added `Size` type.
- Added `doc.go` file.
- `fayl`
    - Added `Entry` type.
    - Added `doc.go` file.
- `collections` package.
    - Added `doc.go` file.

`Changed`
- `Docs`
    - All documentation &mdash; in both russian and english &mdash; has been updated to reflect any aforementioned changes.
## v1.22.0 - 2026-02-06
`Added`
- Updated the [github.com/Polshkrev/goserialize](https://github.com/Polshkrev/goserialize/blob/main/changelogs/en-UK.md#v070---2026-02-06) dependency to its latest version.
- `fayl`
    - Added `Tar` and `Gz` suffix enum values.
- `Docs`
    - Added documentation for the `Wrapper` interface.
## v1.21.0 - 2026-01-30
`Added`
- `collections`
    - Added `Wrapper` type.
    - `Set`
        - To adhere to the new `Wrapper` type, a new `From` method has been added.

`Changed`
- `fayl`
    - `PathFromParts` now takes in a `Suffix` type instead of a string for the `fileType` parametre.
- `collections`
    - `Set`
        - To adhere to the new `Wrapper` type, `ToArray` has been renamed to `Into`.
- `Logger`
    - All `LoggingLevel` enum values are now idiomatic `PascalCase`.

`Fixed`
- `fayl`
    - `Path.AppendAs` no longer appends the absolute path of the operand.
## v1.20.0 - 2026-01-16: The Suffix Update
`Added`
- `fayl`
    - Added `SuffixFromString` function.
    - Added `StringFromSuffix` function.

`Changed`
- `fayl`
    - Both the `SuffixToString` and the `StringToSuffix` global map have been made private.

`Removed`
- `fayl`
    - `yml` serialization support has been removed.
## v1.19.0 - 2026-01-13
`Changed`
- `Logger`
    - `LoggingLevel` is now an `Enum`.
- `Exception`
    - `ExceptionName` is now an `StringEnum`.
## v1.18.0 - 2026-01-13
`Added`
- Added `Enum` type.
- Added `StringEnum` type.
- `fayl`
    - Added `Suffix` enum.
    - Added `SuffixToString` global map.
    - Added `StringToSuffix` global map.
- `tests`
    - `fayl`
        - Added `Suffix` tests.

`Changed`
- `fayl`
    - `OS` is now a `StringEnum`
    - `Path.Suffix` now returns a `Suffix` enum.

`Removed`
- `fayl`
    - Removed `JS` from `OS` enum.
## v1.17.0 - 2025-12-24
`Added`
- `iter`
    - Added `Reverse` iterator.
    - Added `Chain` iterator.
## v1.16.0 - 2025-12-11
`Added`
- Added `trimmer-io/go-csv` as an indirect dependency.

## v1.15.0 - 2025-11-16
`Added`
- A new `ExceptionName` enum has been added.
- `Exception`
    - A new `Is` method has been added.
- `fayl`
    - A new **incomplete** `OS` enum has been added.
- `tests`
    - Added `Exception` tests.

`Changed`
- `Docs`
    - All documentation &mdash; in both russian and english &mdash; has been updated to reflect any aforementioned changes.

## v1.14.0 - 2025-03-14

`Added`
- `fayl`
    - Added `Write` function.
    - Added `WriteList` function.
    - Added `WriteObject` function.
    - Added `writeConcurrent` function.
    - Added `writeRawObject` function.
    - Added `writeRawList` function.
- `Pair`
    - Added `Flip` method.
- `Docs`
    - Added `Write` documentation.
    - Added `WriteList` documentation.
    - Added `WriteObject` documentation.
    - Added `Pair.Flip` documentation.

`Removed`
- `Docs`
    - Removed references to the use of an absolute path in `read.md`
## v1.13.0 - 2025-03-14
`Changed`
- `BurntSushi/toml` is now an indirect dependency.
- `gopkg.in/yaml.v2` is now an indirect dependency.

`Removed`
- `fayl`
    - `read.go`
        - Removed all deprecated types.
        - Removed `getFileType` deprecated function.
        - Removed `sliceToCollection` deprecated function.
        - Removed `encoding/json` dependency.
        - Removed `strings` dependency.
        - Removed `BurntSushi/toml` dependency.
        - Removed `gopkg.in/yaml.v2` dependency.
- `Logger`
    - Removed `append` method.
## v1.12.1 - 2025-03-14
`Fixed`
- `SafeMap`
    - `NewSafeMap` now returns the correct type.
## v1.12.0 - 2025-03-13: The Concurrent Update
`Added`
- Added `SafeArray` struct.
- Added `SafeMap` struct.
- Added `SafeQueue` struct.
- Added `SafeStack` struct.
- `Set`
    - Added `NewSafeSet` function.
- `fayl`
    - Added private `readConcurrent` function.
    - Added `runtime` dependency.
- `Docs`
    - Added `SafeArray` documentation.
    - Added `SafeMap` documentation.
    - Added `SafeQueue` documentation.
    - Added `SafeStack` documentation.
    - Added `NewSafeSet` function documentation.

`Changed`
- `fayl`
    - `Read` is now concurrent.
    - `Read` no longer uses the absolute path.
    - The functions `Read`, `readRawObject`, `readRawList`, `readerListDispatch`, `ReadList`, and `ReadObject` now use a pointer to a `Path`.
    - On `Linux`, `Path.Root` simply returns `/`.

`Removed`
- `Set`
    - The `size` property has been removed.

`Fixed`
- `Docs`
    - Fixed `Map` documentation now mentions the implementation of `View`.
## v1.11.0 - 2025-03-07: The Must Update
`Added`
- A new changelog has appeared. lol.
- `Exception`
    - A new `Must` function has been added.
    - A new private `assignMessage` method has been added.
- `Logger`
    - Added a public getter for the `level` property.
    - Added a public getter and setter for the `name` property.
    - Added a deprecation notice for the private `append` method.
- `Docs`
    - Added documentation for the `Must` function in `exception.md`.
    - Added mention of the new getter and setter methods for the `level` and `name` property in `logger.md`.

`Changed`
- `Logger`
    - The `SetLevel` function now simply sets the level of the logger rather than checking if the parametre and property are the same.
## v1.10.1 - 2025-01-12
`Fixed`
- `fayl`
    - `Read` now uses the abosulte path instead of just obtaining the suffix of the path parametre.
## v1.10.0 - 2025-01-11: The Serialization Update
`Added`
- Added the `goserialize` dependency.
- Added `meta.toml`.
- `Exception`
    - A new public getter for the message property has been added.
    - A new public getter for the name property has been added.
- `Docs`
    - Deprecation notices for the types in the `fayl` package were added.

`Changed`
- `fayl`
    - All the public functions now take in a `Path` struct rather than just a string.
    - The private functions `readRawObject`, `readRawList`, and `readerListDispatch` now use the `Path` struct.
    - The private functions `readRawObject` and `readRawList` now take in a `goserialize.Reader` instead of the **now depricated** internal `Reader` type.
    - The private function `readerListDispatch` and the public function `ReadObject` now use the suffix of the given `Path` struct instead of using the **now depricated** `getFileType` internal function that takes in a string.
    - If the `Read` function fails, the error message uses the new `Message` method from the `Exception` struct instead of the full `Error` method. This is simply a formatting clarification.
    - The private function `readerListDispatch` and the public function `ReadObject` now uses the appropriate `goserialize.Reader` within the function. I.e `goserialize.JSONReader` for a JSON file type.

`Deprecated`
- `fayl`
    - Due to the introduction of the `goserialize` dependency, all the type aliases in the `read.go` file have been deprecated.

`Removed`
- `fayl`
    - The `path/filepath` dependency in `read.go` has been removed.
## v1.9.0 - 2025-01-09
`Added`
- `Mapping`
    - The mapping interface now uses the `View` interface instead of the just using the `Size` interface. The `View` interface also implements the `Size` interface.
- `Map`
    - A new `Collect` method has been added. This method has been added to adhere to the `View` interface.

`Changed`
- `Map`
    - The documentation comment for the `Map` struct now says `"A collection of key-value pairs".`
- `Docs`
    - The russian translation of `array.md` and `pair.md` now use the russian translation of the title.

`Fixed`
- `Docs`
    - Fixed a small capitalization typo in `README.md`.
## v1.8.0 - 2025-01-09
`Added`
- `Docs`
    - Added russian documentation.
    - Added `fayl` documentation links to the table of contents in english `README.md`.
    - Added `path.md` english documentation.

`Removed`
- `Docs`
    - Remove `Iterators` documentation link in english `README.md`

`Fixed`
- `Logger`
    - Fixed typos for the documentation comments for the public `Log` and `Close` methods.
- `Docs`
    - Fixed typos in the `array.md` english documentation.
    - Fixed typos in the `collections.md` english documentation.
    - Fixed typos in the `set.md` english documentation.
    - Fixed typos in the `stack.md` english documentation.
    - Fixed typos in the `exception.md` english documentation.
    - Fixed typos in the `version.md` english documentation.
## v1.7.1 - 2025-01-09
`Changed`
- `Queue`
    - The `Remove` method is now implemented.
## v1.7.0 - 2025-01-09
`Added`
- `fayl`
    - Added `Path` struct.

`Changed`
- `Logger`
    - The private global constants `__AVAILABLE_OUPUTS` and `__TIMESTAMP_FORMAT`, as well as the private global variable `__OUTPUT_COUNT` have been renamed to be more idiomatic.
- `Stack`
    - The `Remove` method is now implemented. The documentation comment has been updated to indicate as such.
- `Set`
    - If the `Return` method fails due to the set being empty, the returned error message simply now indicates as such rather than returning a message containing the irrelevant index passed into the method.

`Fixed`
- `Set`
    - Fixed typo in the returned error message in the `Update` method.
## v1.6.0 - 2024-12-26
`Added`
- `Version`
    - Added `NumberString` method.
## v1.5.0 - 2024-12-26
`Added`
- `Logger`
    - Added `SetLevel` method.
- `Version`
    - Added `IsZero` method.
- `tests`
    - `Version`
        - Added `IsZero` tests.
- `Docs`
    - Added mention of `IsZero` method in the `version.md` english documentation.
    - Added mention of `IsPublic` method in the `version.md` english documentation.
    - Added mentions of numeric compare methods in the `version.md` english documentation.
## v1.4.2 - 2024-12-26
`Added`
- `fayl`
    - Added support for the `yml` file extension in the private `readerListDispatch` function in the `read.go` file.
## v1.4.1 - 2024-12-26
`Changed`
- `Logger`
    - The `outputs` property of the logger is now a sized array, replacing a slice.
`Fixed`
- `fayl`
    - Fixed typo in the documentation comment for `Reader` in the `read.go` file.
## v1.4.0 - 2024-12-25 🎅
`Added`
- Added the `BurntSushi/toml` dependency.
- Added the `gopkg.in/yaml.v2` dependency.
- `fayl`
    - Added standardized file types. I.e `JSONType`...
    - Added `Reader` type.
    - Added each specific reader of each supported type. I.e `JSONReader` for the `JSONType`...
    - Added the private `getFileType` function.
    - Added the private `readRawObject` function.
    - Added the private `readRawList` function.
    - Added the private `readerListDispatch` function.
- `Docs`
    - Added the `read.md` english documentation.

`Changed`
- `fayl`
    - The public `ReadFile` function has been renamed to `Read`.
    - The public `ReadJSONList` function has been renamed to `ReadList`.
    - The public `ReadJSONList` function has been renamed to `ReadObject`.
    - Each of the renamed function have been renamed due to the implementation of each function no longer relying on specifically the file being a `JSON` file.
## v1.3.1 - 2024-12-25 🎅
`Changed`
- `fayl`
    - The public `ReadFile` function now returns an `Exception` along with a slice of bytes.
    - The public `ReadJSONList` function now returns an `Exception` along with a `View`.
    - The public `ReadJSONObject` function now returns an `Exception` along with a type pointer.

`Removed`
- `tests`
    - `Set`
        - Removed `Remove` tests. LOL.
## v1.3.0 - 2024-12-19
`Added`
- `Array`
    - Added `Update` method.
- `Collection`
    - Added `Update` method.
- `Queue`
    - Added `Update` method.
- `Set`
    - Added `Update` method.
- `Stack`
    - Added `Update` method.
- `tests`
    - `Array`
        - Added `Update` tests.
    - `Map`
        - Added `Update` tests.
    - `Queue`
        - Added `Update` tests.
    - `Set`
        - Added `Update` tests.
    - `Stack`
        - Added `Update` tests.
- `Docs`
    - Added mentions of updating to `array.md`, `queue.md`, and `stack.md`.
## v1.2.0 - 2024-12-18
`Added`
- Added `TODO.md` to `gitignore`.
- `Mapping`
    - Added `Update` method.
- `Map`
    - Added `Update` method.
- `Docs`
    - Added the `Array` english documentation.
    - Added the `Map` english documentation.
    - Added the `Pair` english documentation.
    - Added the `Queue` english documentation.
    - Added the `Set` english documentation.
    - Added the `Stack` english documentation.
    - Added the `Exception` english documentation.
- `tests`
    - Added `Array` tests.
    - Added `Iter` tests.
    - Added `Map` tests.
    - Added `Queue` tests.
    - Added `Set` tests.
    - Added `Stack` tests.

`Changed`
- The run command now builds all files in `build.yml`.
- The test command now restricts its tests to everything in the `tests` folder.
## v1.1.1 - 2024-12-18
`Added`
- Added the `-v` flag to the test command in `test.yml`
- `tests`
    - Added `Iter` tests.
    - Added `Version` tests.

`Changed`
- `Array`
    - The `At` and `Remove` methods now checks if the array is empty. If the array is empty, an `IndexOutOfRangeError` is returned.
- `Map`
    - The `At` and `Remove` methods now checks if the map is empty. If the map is empty, a `KeyError` is returned.
- `Queue`
    - The `At` method now checks if the queue is empty. If the queue is empty, an `IndexOutOfRangeError` is returned.
- `Set`
    - The documentation comments for the `Append` and `Extend` methods have been extended.
    - The `Remove` method now checks if the set is empty. If the set is empty, an `IndexOutOfRangeError` is returned.
    - The `Discard` method now checks if the set is empty. If the set is empty, the method returns with no exception without modifying the set.
- `Stack`
    - The `At` method now checks if the stack is empty. If the stack is empty, an `IndexOutOfRangeError` is returned.
## v1.1.0 - 2024-12-13
`Added`
- `fayl`
    - Added `ReadFile` function.
    - Added `ReadJSONList` function.
    - Added `ReadJSONObject` function.
    - Added private `sliceToCollection` function.
## v1.0.0 - 2024-12-05
`Added`
- Added the `View` interface.
- `Array`
    - Added `Collect` method.
- `Collection`
    - Added `View` interface.
- `Queue`
    - Added `Collect` method.
- `Set`
    - Added `Collect` method.
    - Added `At` method.
- `Stack`
    - Added `Collect` method.
- `Logger`
    - Added documentation comments.
- `Version`
    - Added documentation comments.
- `Docs`
    - Added english documentation.
`Changed`
- `Array`
    - The `Extend` method now takes a `View` replacing a slice.
- `Collection`
    - The `Extend` method now takes a `View` replacing a slice.
- `Iter`
    - The `Enumerate` method now takes a `View` replacing a slice.
    - The `In` method now takes a `View` replacing a slice.
- `Queue`
    - The `Extend` method now takes a `View` replacing a slice.
- `Set`
    - The set now uses the internal `Mapping` interface replacing a built-in map.
    - The `Extend` method now takes a `View` replacing a slice.
    - The `Items` method now returns a pointer to the keys of the mapping instead of returning a pointer to the internal mapping in its entirety. This is more aligned with the expected behaviour of a set.
- `Stack`
    - The `Extend` method now takes a `View` replacing a slice.

`Removed`
- `Set`
    - The `ToSlice` method has been removed.
## v0.0.9 - 2024-12-05
`Added`
- Added `Sized` interface.
- `Array`
    - Added documentation comments.
- `Collection`
    - Added `Sized` interface.
    - Added documentation comments.
- `Iter`
    - Added documentation comments.
- `Mapping`
    - Added `Sized` interface.
    - Added documentation comments.
- `Map`
    - Added documentation comments.
- `Queue`
    - Added documentation comments.
- `Set`
    - Added `IsEmpty` method.
    - Added documentation comments.
- `Stack`
    - Added documentation comments.
- `Exception`
    - Added documentation comments.
- `tests`
    - Added `Pair` tests.
- `Docs`
    - Added `Go Reference` link to `README.md`.
## v0.0.8 - 2024-12-04
`Added`
- Added `Pair` struct.
- Added `build.yml`.
- Added `test.yml`.
- `tests`
    - `Version`
        - Added `TestNewVersionZerosOut` test case.
- `Docs`
    - Added `Build` badge link to `README.md`.
    - Added `Test` badge link to `README.md`.
    - Added english documentation link to `README.md`.
    - Added the `README.md` english documentation.
## v0.0.7 - 2024-11-19
`Changed`
- `Logger`
    - The `Log` method now uses the private `publishMessage` function replacing a `bufio.Writer`.
    - The private `buildMessage` function has been replaced by the private `publishMessage` function.
## v0.0.6 - 2024-11-17
`Added`
- `Iter`
    - Added `In` function.

`Changed`
- `Logger`
    - The global constants `AVAILABLE_OUTPUTS` and `TIMESTAMP_FORMAT`, as well as the global variable `OUTPUT_COUNT` are now private.
    - The `Write` function has been renamed to `Log`.
## v0.0.5 - 2024-11-15
`Added`
- Added `Array` struct.
- Added `Collection` interface.
- Added `Enumerate` function.
- Added `Map` struct.
- Added `Mapping` interface.
- Added `Queue` struct.
- Added `Set` struct.
- Added `Stack` struct.
## v0.0.4 - 2024-11-14
`Added`
- `Logger`
    - Added `Close` method.
## v0.0.3 - 2024-11-14
`Added`
- Added `Logger` struct.
- Added `LoggingLevel` enum.
## v0.0.2 - 2024-11-13
`Removed`
- Removed `release.yaml`.
## v0.0.1 - 2024-11-12
`Added`
- Added `Version` struct.
- Added `Exception` struct.
- Added `Collection` interface.
- Added `Array` struct.
- Added `Mapping` interface.
- Added `Map` struct.
- Added `Set` struct.
- Added `Queue` struct.
- Added `Stack` struct.