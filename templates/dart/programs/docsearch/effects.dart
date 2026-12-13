// The fake writes of the programs: each index reports to one of them.
import 'fakes/fs.dart';
import 'index.dart';

/// Keeps nothing: the outs below extend it and write only the lines they keep.
class NopOut implements Out {
  @override
  void terms(String line) {
    {{probe}}
  }

  @override
  void tags(String line) {
    {{probe}}
  }

  @override
  void names(String line) {
    {{probe}}
  }

  @override
  void docs(String line) {
    {{probe}}
  }

  @override
  void audit(String line) {
    {{probe}}
  }

  @override
  void err(String text) {
    {{probe}}
  }
}

/// The fake writes of the primary index: the snapshot, the audit file and the error log.
class Effects implements Out {
  final FS fs = FS();

  @override
  void terms(String line) {
    {{probe}}
    fs.append('snapshot', line);
    {{sink "k-terms"}}sinkString('k-terms', line);
  }

  @override
  void tags(String line) {
    {{probe}}
    fs.append('snapshot', line);
    {{sink "k-tags"}}sinkString('k-tags', line);
  }

  @override
  void names(String line) {
    {{probe}}
    fs.append('snapshot', line);
    {{sink "k-names"}}sinkString('k-names', line);
  }

  @override
  void docs(String line) {
    {{probe}}
    fs.append('snapshot', line);
    {{sink "k-docs"}}sinkString('k-docs', line);
  }

  @override
  void audit(String line) {
    {{probe}}
    fs.append('audit', line);
    {{sink "k-audit"}}sinkString('k-audit', line);
  }

  @override
  void err(String text) {
    {{probe}}
    fs.append('errors', text);
    {{sink "k-err"}}sinkString('k-err', text);
  }
}

/// The replica's out: one snapshot file for every section, and nothing else.
class Mirror extends NopOut {
  final FS fs = FS();

  void _write(String line) {
    {{probe}}
    fs.append('mirror', line);
    {{sink "k-mirror"}}sinkString('k-mirror', line);
  }

  @override
  void terms(String line) {
    {{probe}}
    _write(line);
  }

  @override
  void tags(String line) {
    {{probe}}
    _write(line);
  }

  @override
  void names(String line) {
    {{probe}}
    _write(line);
  }

  @override
  void docs(String line) {
    {{probe}}
    _write(line);
  }
}
