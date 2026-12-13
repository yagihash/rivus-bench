// The fake writes of the programs: each index reports to one of them.
import 'fakes/fs.dart';
import 'index.dart';
import 'query.dart' show Log;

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

/// The out of the index in the search scenarios: nothing of the snapshot is kept.
class Muted extends NopOut {}

/// Keeps nothing: the logs below extend it and write only the lines they keep.
class NopLog implements Log {
  @override
  void query(String line) {
    
  }

  @override
  void page(String line) {
    
  }

  @override
  void hit(String line) {
    
  }

  @override
  void recent(String line) {
    
  }

  @override
  void snippet(String line) {
    
  }

  @override
  void slow(String line) {
    
  }

  @override
  void cacheKey(String key) {
    
  }
}

/// The query log of the primary tenant: one file, and a sink for each kind of line.
class Qlog implements Log {
  final FS fs = FS();

  @override
  void query(String line) {
    
    fs.append('query', line);
    sinkString('k-qlog', line);
  }

  @override
  void page(String line) {
    
    fs.append('query', line);
    sinkString('k-qpage', line);
  }

  @override
  void hit(String line) {
    
    fs.append('query', line);
    sinkString('k-qhits', line);
  }

  @override
  void recent(String line) {
    
    fs.append('query', line);
    sinkString('k-qrec', line);
  }

  @override
  void snippet(String line) {
    
    fs.append('query', line);
    sinkString('k-qsnip', line);
  }

  @override
  void slow(String line) {
    
    fs.append('alerts', line);
    sinkString('k-qslow', line);
  }

  @override
  void cacheKey(String key) {
    
    fs.append('cache', key);
    sinkString('k-ckey', key);
  }
}

/// The log of the second tenant: it keeps its query lines and cache keys, and nothing else.
class Quiet extends NopLog {
  final FS fs = FS();

  @override
  void query(String line) {
    
    fs.append('query2', line);
    sinkString('k-qlog2', line);
  }

  @override
  void cacheKey(String key) {
    
    fs.append('cache2', key);
    sinkString('k-ckey2', key);
  }
}
