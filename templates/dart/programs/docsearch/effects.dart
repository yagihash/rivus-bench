// The fake writes of the programs: each index reports to one of them.
import 'fakes/db.dart';
import 'fakes/fs.dart';
import 'fakes/net.dart';
import 'index.dart';
import 'query.dart' show Log;
import 'report.dart' as report;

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

/// The out of the index in the search scenarios: nothing of the snapshot is kept.
class Muted extends NopOut {}

/// Keeps nothing: the logs below extend it and write only the lines they keep.
class NopLog implements Log {
  @override
  void query(String line) {
    {{probe}}
  }

  @override
  void page(String line) {
    {{probe}}
  }

  @override
  void hit(String line) {
    {{probe}}
  }

  @override
  void recent(String line) {
    {{probe}}
  }

  @override
  void snippet(String line) {
    {{probe}}
  }

  @override
  void slow(String line) {
    {{probe}}
  }

  @override
  void cacheKey(String key) {
    {{probe}}
  }
}

/// The query log of the primary tenant: one file, and a sink for each kind of line.
class Qlog implements Log {
  final FS fs = FS();

  @override
  void query(String line) {
    {{probe}}
    fs.append('query', line);
    {{sink "k-qlog"}}sinkString('k-qlog', line);
  }

  @override
  void page(String line) {
    {{probe}}
    fs.append('query', line);
    {{sink "k-qpage"}}sinkString('k-qpage', line);
  }

  @override
  void hit(String line) {
    {{probe}}
    fs.append('query', line);
    {{sink "k-qhits"}}sinkString('k-qhits', line);
  }

  @override
  void recent(String line) {
    {{probe}}
    fs.append('query', line);
    {{sink "k-qrec"}}sinkString('k-qrec', line);
  }

  @override
  void snippet(String line) {
    {{probe}}
    fs.append('query', line);
    {{sink "k-qsnip"}}sinkString('k-qsnip', line);
  }

  @override
  void slow(String line) {
    {{probe}}
    fs.append('alerts', line);
    {{sink "k-qslow"}}sinkString('k-qslow', line);
  }

  @override
  void cacheKey(String key) {
    {{probe}}
    fs.append('cache', key);
    {{sink "k-ckey"}}sinkString('k-ckey', key);
  }
}

/// The log of the second tenant: it keeps its query lines and cache keys, and nothing else.
class Quiet extends NopLog {
  final FS fs = FS();

  @override
  void query(String line) {
    {{probe}}
    fs.append('query2', line);
    {{sink "k-qlog2"}}sinkString('k-qlog2', line);
  }

  @override
  void cacheKey(String key) {
    {{probe}}
    fs.append('cache2', key);
    {{sink "k-ckey2"}}sinkString('k-ckey2', key);
  }
}

/// The query log of the report scenarios: the search that they run keeps no line.
class Silent extends NopLog {}

/// Keeps nothing: the report outs below extend it and write only the lines they keep.
class NopBox implements report.Out {
  @override
  void page(String body) {
    {{probe}}
  }

  @override
  void export(String line) {
    {{probe}}
  }

  @override
  void metric(String line) {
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

  @override
  void suggest(String list) {
    {{probe}}
  }

  @override
  void alert(String line) {
    {{probe}}
  }
}

/// The fake writes of the report of the primary tenant: the page, the suggestions and the alert go over the network, the export and the
/// audit line into files, and the metric into the database.
class Outbox implements report.Out {
  final Conn conn = Conn();
  final FS fs = FS();
  final DB db = DB();

  @override
  void page(String body) {
    {{probe}}
    conn.write(Frame(1, 0, body));
    {{sink "k-rpage"}}sinkString('k-rpage', body);
  }

  @override
  void export(String line) {
    {{probe}}
    fs.append('export', line);
    {{sink "k-rexport"}}sinkString('k-rexport', line);
  }

  @override
  void metric(String line) {
    {{probe}}
    db.insert(Row(0, line, 0, ''));
    {{sink "k-rmetric"}}sinkString('k-rmetric', line);
  }

  @override
  void audit(String line) {
    {{probe}}
    fs.append('report-audit', line);
    {{sink "k-raudit"}}sinkString('k-raudit', line);
  }

  @override
  void err(String text) {
    {{probe}}
    fs.append('report-errors', text);
    {{sink "k-rerr"}}sinkString('k-rerr', text);
  }

  @override
  void suggest(String list) {
    {{probe}}
    conn.write(Frame(2, 0, list));
    {{sink "k-rsuggest"}}sinkString('k-rsuggest', list);
  }

  @override
  void alert(String line) {
    {{probe}}
    conn.write(Frame(3, 0, line));
    {{sink "k-ralert"}}sinkString('k-ralert', line);
  }
}

/// The report out of the second tenant: it keeps its metric and its audit line, and nothing else.
class Sidebox extends NopBox {
  final FS fs = FS();
  final DB db = DB();

  @override
  void metric(String line) {
    {{probe}}
    db.insert(Row(0, line, 0, ''));
    {{sink "k-rmetric2"}}sinkString('k-rmetric2', line);
  }

  @override
  void audit(String line) {
    {{probe}}
    fs.append('report-audit2', line);
    {{sink "k-raudit2"}}sinkString('k-raudit2', line);
  }
}

/// The report out of the mirror: it keeps the suggestion list, and nothing else.
class Replica extends NopBox {
  final Conn conn = Conn();

  @override
  void suggest(String list) {
    {{probe}}
    conn.write(Frame(2, 0, list));
    {{sink "k-rsuggest2"}}sinkString('k-rsuggest2', list);
  }
}
