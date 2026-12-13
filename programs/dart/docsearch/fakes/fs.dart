// The fake file system: an ordered list of files found by linear search. A missing path is a value, not an exception.

/// A path and its content.
class FileEntry {
  final String path;
  String content;

  FileEntry(this.path, this.content) {
    {{probe}}
  }
}

/// The fake file system.
class FS {
  final List<FileEntry> _files = [];

  int _find(String path) {
    {{probe}}
    for (var i = 0; i < _files.length; i++) {
      if (_files[i].path == path) {
        return i;
      }
    }
    return -1;
  }

  /// Says whether the path exists.
  bool open(String path) {
    {{probe}}
    return _find(path) >= 0;
  }

  /// The content of the path, and '' for a missing path.
  String readAll(String path) {
    {{probe}}
    final i = _find(path);
    return i >= 0 ? _files[i].content : '';
  }

  /// Replaces the content of the path, and creates the file if it is missing.
  void writeFile(String path, String content) {
    {{probe}}
    final i = _find(path);
    if (i >= 0) {
      _files[i].content = content;
      return;
    }
    _files.add(FileEntry(path, content));
  }

  /// Adds a line (and a newline) to the content of the path.
  void append(String path, String line) {
    {{probe}}
    writeFile(path, '${readAll(path)}$line\n');
  }
}
