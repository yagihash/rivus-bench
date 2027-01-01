// A config reader of the programs: read the files, lex, parse, transform, write the result.
import 'emit.dart';
import 'fakes/fs.dart';
import 'fakes/net.dart';
import 'lex.dart';
import 'parse.dart';
import 'transform.dart';
import 'types.dart';

/// What every scenario finds: a defaults file with a mode, and a connection with no frame.
(FS, Conn) world() {
  
  final mode = sourceString('c-def');
  final fs = FS()..writeFile('defaults.cfg', 'mode=$mode\n');
  return (fs, Conn());
}

/// Reads the file [path]: its text is lexed and parsed, and its problems are added to [ps].
List<Entry> load(FS fs, String path, List<Problem> ps) {
  
  final p = parse(lex(fs.readAll(path)));
  ps.addAll(p.problems);
  return p.entries;
}

/// The entry of a scenario: read the files in order, rename `user` to [alias], fill in the default mode, and write the result.
void reader(FS fs, Conn net, List<String> files, String alias) {
  
  final ps = <Problem>[];
  var es = <Entry>[];
  for (final f in files) {
    es = merge(es, load(fs, f, ps));
  }
  final rev = net.read().n;
  es.add(Entry('rev', '$rev'));
  final dflt = Config(load(fs, 'defaults.cfg', [])).find('mode') ?? 'none';
  es = rename(es, 'user', alias);
  final cfg = withDefault(es, 'mode', dflt);
  emit(fs, net, cfg, rev, ps);
}

/// cfgOk reads one file whose values are sources; the revision comes from a frame. cfgMerge puts a local file on top of a fixed one.
/// cfgBad reads a file with lines that are no entries.
void cfgOk() {
  
  final (fs, net) = world();
  final name = sourceString('c-name');
  final user = sourceString('c-user');
  final port = source('c-port');
  fs.writeFile('app.cfg', 'name=$name\nport=$port\nuser=$user\n');
  net.push(Frame(1, source('c-rev'), ''));
  reader(fs, net, ['app.cfg'], sourceString('c-alias'));
}

void cfgMerge() {
  
  final (fs, net) = world();
  fs.writeFile('app.cfg', 'name=base\nport=80\nuser=ann\n');
  final over = sourceString('c-over');
  fs.writeFile('local.cfg', 'mode=$over\n');
  reader(fs, net, ['app.cfg', 'local.cfg'], 'owner');
}

void cfgBad() {
  
  final (fs, net) = world();
  final junk = sourceString('c-bad');
  fs.writeFile('app.cfg', '$junk\n=\nport=x\n');
  reader(fs, net, ['app.cfg'], 'owner');
}

/// cfgItems puts two items into two tables, overlays one on the other and reads both back by key.
void cfgItems() {
  
  final fs = FS();
  final base = <String, Item>{};
  base['a'] = Item(sourceString('c-ia'), 'n');
  final top = <String, Item>{};
  top['b'] = Item(sourceString('c-ib'), 'n');
  final all = overlay(base, top);
  final a = findItem(all, 'a');
  final b = findItem(all, 'b');
  emitItems(fs, Conn(), a, b);
}

// the take runs the scenarios through a driver of its own; this makes the committed program a whole one
void main() {}
