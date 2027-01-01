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
  {{probe}}
  final mode = {{source "c-def"}}sourceString('c-def');
  final fs = FS()..writeFile('defaults.cfg', 'mode=$mode\n');
  return (fs, Conn());
}

/// Reads the file [path]: its text is lexed and parsed, and its problems are added to [ps].
List<Entry> load(FS fs, String path, List<Problem> ps) {
  {{probe}}
  final p = {{layer "parse"}}parse({{layer "lex"}}lex(fs.readAll(path)));
  ps.addAll(p.problems);
  return p.entries;
}

/// The entry of a scenario: read the files in order, rename `user` to [alias], fill in the default mode, and write the result.
void reader(FS fs, Conn net, List<String> files, String alias) {
  {{probe}}
  final ps = <Problem>[];
  var es = <Entry>[];
  for (final f in files) {
    es = {{layer "mrg"}}merge(es, load(fs, f, ps));
  }
  final rev = net.read().n;
  es.add(Entry('rev', '$rev'));
  final dflt = Config(load(fs, 'defaults.cfg', [])).find('mode') ?? 'none';
  es = {{layer "ren"}}rename(es, 'user', alias);
  final cfg = {{layer "dflt"}}withDefault(es, 'mode', dflt);
  {{layer "emit"}}emit(fs, net, cfg, rev, ps);
}

/// cfgOk reads one file whose values are sources; the revision comes from a frame. cfgMerge puts a local file on top of a fixed one.
/// cfgBad reads a file with lines that are no entries.
void cfgOk() {
  {{probe}}
  final (fs, net) = world();
  final name = {{source "c-name"}}sourceString('c-name');
  final user = {{source "c-user"}}sourceString('c-user');
  final port = {{source "c-port"}}source('c-port');
  fs.writeFile('app.cfg', 'name=$name\nport=$port\nuser=$user\n');
  net.push(Frame(1, {{source "c-rev"}}source('c-rev'), ''));
  reader(fs, net, ['app.cfg'], {{source "c-alias"}}sourceString('c-alias'));
}

void cfgMerge() {
  {{probe}}
  final (fs, net) = world();
  fs.writeFile('app.cfg', 'name=base\nport=80\nuser=ann\n');
  final over = {{source "c-over"}}sourceString('c-over');
  fs.writeFile('local.cfg', 'mode=$over\n');
  reader(fs, net, ['app.cfg', 'local.cfg'], 'owner');
}

void cfgBad() {
  {{probe}}
  final (fs, net) = world();
  final junk = {{source "c-bad"}}sourceString('c-bad');
  fs.writeFile('app.cfg', '$junk\n=\nport=x\n');
  reader(fs, net, ['app.cfg'], 'owner');
}

/// cfgItems puts two items into two tables, overlays one on the other and reads both back by key.
void cfgItems() {
  {{probe}}
  final fs = FS();
  final base = <String, Item>{};
  base['a'] = {{layer "iput"}}Item({{source "c-ia"}}sourceString('c-ia'), 'n');
  final top = <String, Item>{};
  top['b'] = Item({{source "c-ib"}}sourceString('c-ib'), 'n');
  final all = {{layer "imerge"}}overlay(base, top);
  final a = {{layer "ifa"}}findItem(all, 'a');
  final b = {{layer "ifb"}}findItem(all, 'b');
  {{layer "iemit"}}emitItems(fs, Conn(), a, b);
}

// the take runs the scenarios through a driver of its own; this makes the committed program a whole one
void main() {}
