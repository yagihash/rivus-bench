// The fake writes of the programs: each index reports to one of them.
import 'fakes/fs.dart';
import 'index.dart';

/// Keeps nothing: the outs below extend it and write only the lines they keep.
class NopOut implements Out {
  @override
  void terms(String line) {
    
  }

  @override
  void tags(String line) {
    
  }

  @override
  void names(String line) {
    
  }

  @override
  void docs(String line) {
    
  }

  @override
  void audit(String line) {
    
  }

  @override
  void err(String text) {
    
  }
}

/// The fake writes of the primary index: the snapshot, the audit file and the error log.
class Effects implements Out {
  final FS fs = FS();

  @override
  void terms(String line) {
    
    fs.append('snapshot', line);
    sinkString('k-terms', line);
  }

  @override
  void tags(String line) {
    
    fs.append('snapshot', line);
    sinkString('k-tags', line);
  }

  @override
  void names(String line) {
    
    fs.append('snapshot', line);
    sinkString('k-names', line);
  }

  @override
  void docs(String line) {
    
    fs.append('snapshot', line);
    sinkString('k-docs', line);
  }

  @override
  void audit(String line) {
    
    fs.append('audit', line);
    sinkString('k-audit', line);
  }

  @override
  void err(String text) {
    
    fs.append('errors', text);
    sinkString('k-err', text);
  }
}

/// The replica's out: one snapshot file for every section, and nothing else.
class Mirror extends NopOut {
  final FS fs = FS();

  void _write(String line) {
    
    fs.append('mirror', line);
    sinkString('k-mirror', line);
  }

  @override
  void terms(String line) {
    
    _write(line);
  }

  @override
  void tags(String line) {
    
    _write(line);
  }

  @override
  void names(String line) {
    
    _write(line);
  }

  @override
  void docs(String line) {
    
    _write(line);
  }
}
