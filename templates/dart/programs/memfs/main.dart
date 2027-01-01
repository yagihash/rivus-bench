// A small in-memory file system: a tree of directories that hold files and links, hard links that give one node two names, and open
// handles that write through to a node.
import 'effects.dart';
import 'feed.dart';
import 'handle.dart' as handle;
import 'journal.dart' as journal;
import 'model.dart';
import 'mount.dart' as mount;
import 'node.dart' as node;
import 'report.dart' as report;
import 'snap.dart' as snap;
import 'tree.dart' as tree;

/// fsCreate creates a file, a second one and a link in the root, lists the root, exports its first name and the text of the file, and
/// states the link and an attribute of a node that is set by the name of the attribute.
void fsCreate() {
  {{probe}}
  final out = Effects();
  final r = {{layer "fc"}}feed(wire([request()]))[0];
  final root = tree.newDir('/');
  final mine = Meta(owner: r.owner, group: r.group, mode: '0644');
  root.{{layer "cadd"}}add(r.name, node.{{layer "cnf"}}newFile(r.name, r.body, mine));
  root.add(r.other, node.newFile(r.other, 'x', Meta(owner: 'root', group: 'wheel', mode: '0600')));
  root.{{layer "cadl"}}add('lnk', node.{{layer "cnl"}}newLink('lnk', r.target));
  tree.{{layer "cls"}}ls(root, out);
  tree.{{layer "chd"}}head(root, out);
  final file = root.open(r.name);
  out.{{layer "cex"}}export(file!.{{layer "crd"}}read());
  final lnk = root.open('lnk');
  out.{{layer "cst"}}stat(lnk!.{{layer "clr"}}read());
  final m = Meta();
  m.{{layer "csg"}}setGen('owner', r.owner);
  m.setGen('mode', r.mode);
  out.{{layer "cst2"}}stat(m.{{layer "cgg"}}getGen('owner'));
}

/// fsWrite fills the two files of the root with a text, exports the second one, fills a scratch directory twice and exports its first
/// file to the scratch out, opens the first file to set its owner and group and closes it, states an attribute that is set by name, exports
/// a group that is set by a generated dispatch, and replays a journal in a database and one in memory.
void fsWrite() {
  {{probe}}
  final out = Effects();
  final tmp = Scratch();
  final r = {{layer "fw"}}feed(wire([request()]))[0];
  final root = tree.newDir('/');
  final a = node.newFile('a.txt', '', Meta(owner: 'root', group: 'wheel', mode: '0644'));
  root.add('a.txt', a);
  root.add('b.txt', node.newFile('b.txt', '', Meta(owner: 'root', group: 'wheel', mode: '0644')));
  root.{{layer "wfl"}}fill(r.body);
  final es = root.entries();
  out.{{layer "wex"}}export(es[1].node.{{layer "wrd"}}read());
  final cp = tree.newDir('tmp');
  cp.add('d.txt', node.newFile('d.txt', '', Meta(owner: 'root', group: 'wheel', mode: '0644')));
  cp.fill(r.hint);
  cp.fill('clean');
  final cs = cp.entries();
  tmp.export(cs[0].node.read());
  final h = handle.open(a, handle.Options());
  h.{{layer "wso"}}setOwner(r.owner);
  h.setGroup(r.group);
  h.{{layer "wcl"}}close(out);
  final m = Meta();
  m.{{layer "wset"}}set('owner', r.owner);
  m.set('mode', r.mode);
  out.{{layer "wst"}}stat(m.{{layer "wget"}}get('owner'));
  final g = Meta();
  g.{{layer "wsg"}}setGen('group', r.group);
  g.setGen('grp2', r.xkey);
  out.{{layer "wex2"}}export(g.{{layer "wgg"}}getGen('group'));
  final jr = journal.newDB();
  jr.{{layer "wja"}}append(journal.Record('create', r.name));
  jr.{{layer "wjr"}}replay(out);
  final mj = journal.newMem();
  mj.append(journal.Record('tmp', 'scratch'));
  mj.replay(tmp);
}

/// fsLink makes a hard link to a file and writes through it, opens the file and writes through the handle, and reads the file back through
/// its first name each time. A scratch copy of the same file is never written. The handle's trace switch is off.
void fsLink() {
  {{probe}}
  final out = Effects();
  final tmp = Scratch();
  final r = {{layer "fl"}}feed(wire([request()]))[0];
  final root = tree.newDir('/');
  root.add('a', node.newFile('a', '', Meta(owner: 'root', group: 'wheel', mode: '0644')));
  root.link('b', 'a');
  final b = root.open('b');
  b!.{{layer "lbw"}}write(r.hint);
  final a = root.open('a');
  out.{{layer "lex1"}}export(a!.{{layer "lrd1"}}read());
  final h = handle.open(a, handle.Options());
  h.{{layer "lhw"}}write(r.body);
  out.{{layer "lex2"}}export(a.{{layer "lrd2"}}read());
  h.setGroup(r.group);
  h.close(out);
  out.{{layer "lex3"}}export(tree.{{layer "ljn"}}join('/', r.name));
  out.stat(tree.join('/', 'etc'));
  out.stat(redact(r.mode));
  final meta = a.meta();
  meta.mode = r.other;
  meta.mode = '0644';
  out.stat(meta.mode);
  final cp = tree.newDir('copy');
  cp.add('a', node.newFile('a', '', Meta(owner: 'root', group: 'wheel', mode: '0644')));
  final c = cp.open('a');
  tmp.export(c!.read());
}

/// fsStat writes a value over the extended attributes of a node and states them, and sets the owner of two handles in the slots of a
/// table, and closes the first.
void fsStat() {
  {{probe}}
  final out = Effects();
  final r = {{layer "fs"}}feed(wire([request()]))[0];
  final m = Meta();
  m.setX(r.xkey, 'a');
  m.setX('zz', 'b');
  m.{{layer "sfx"}}fillX(r.xval);
  out.{{layer "sst"}}stat(m.{{layer "sxp"}}xPage());
  final tbl = handle.Table();
  tbl.slots[0] = handle.open(node.newFile('a', '', Meta(owner: 'root', group: 'wheel', mode: '0644')), handle.Options());
  tbl.slots[1] = handle.open(node.newFile('b', '', Meta(owner: 'root', group: 'wheel', mode: '0644')), handle.Options());
  tbl.slots[0]!.{{layer "sso"}}setOwner(r.user);
  tbl.slots[1]!.setOwner(r.cwd);
  tbl.slots[0]!.{{layer "ssc"}}close(out);
  final tmp = Scratch();
  final m2 = Meta();
  m2.setX('a', '1');
  tmp.export(m2.xPage());
  final tbl2 = handle.Table();
  tbl2.slots[0] = handle.open(node.newFile('c', '', meta()), handle.Options());
  tmp.export(tbl2.first());
}

/// fsWalk scans a directory of three files for the first, reads the first of two records of a journal, and walks the directory through
/// three pipelines of closures: four stacked, a list of stages of which one is picked, and a maker that returns closures five levels down.
/// The second pipeline of four, the second stage and the second maker are built and never called.
void fsWalk() {
  {{probe}}
  final out = Effects();
  final r = {{layer "fk"}}feed(wire([request()]))[0];
  final d = tree.newDir('/');
  d.{{layer "wla"}}add('a.txt', node.newFile('a.txt', r.body, Meta(owner: 'root', group: 'wheel', mode: '0644')));
  d.add('b.txt', node.newFile('b.txt', r.hint, Meta(owner: 'root', group: 'wheel', mode: '0644')));
  tree.{{layer "wsc"}}scan(d, 'a.txt', out);
  d.add('c.txt', node.newFile('c.txt', r.xval, meta()));
  final jr = journal.newDB();
  jr.{{layer "wj1"}}append(journal.Record('create', r.name));
  jr.append(journal.Record('create', r.other));
  final rec = jr.{{layer "wjn"}}next();
  out.{{layer "wjo"}}journal(rec.op + ' ' + rec.name);
  out.journal(redact(r.xkey));
  final n = report.Counter();
  void base(tree.Entry e) {
    {{probe}}
  }

  final v1 = report.{{layer "pb1"}}build(base, [report.filter(), report.count(n), report.gate('zz'), report.label(out, r.label)]);
  final v2 = report.build(base, [report.filter(), report.count(n), report.gate('zz'), report.label(out, r.cwd)]);
  tree.{{layer "pw1"}}walk(d, v1);
  final sa = report.quotaStage(out, report.Quota(r.quota));
  final sb = report.quotaStage(out, report.Quota(r.xkey));
  final List<report.Stage> stages = [sa, sb];
  final v3 = report.{{layer "pb3"}}build(base, [stages[0].apply]);
  tree.{{layer "pw3"}}walk(d, v3);
  final c1 = report.{{layer "pm"}}manifest(r.slabel);
  final c2 = c1('a');
  final c3 = c2('b');
  final c4 = c3('c');
  final c5 = c4('d');
  c5{{layer "pmc"}}(out);
  final other = report.manifest(r.other);
  v2.toString();
  other.toString();
}

/// fsSnap snapshots a file whose text is a hint, writes the file afterwards, replaces the attributes of the snapshot by a value that holds
/// an extended attribute and the group, and reports the snapshot.
void fsSnap() {
  {{probe}}
  final out = Effects();
  final r = {{layer "fn"}}feed(wire([request()]))[0];
  final f = node.newFile('a.txt', '', Meta(owner: 'root', group: 'wheel', mode: '0644', xattr: {'k': 'init'}));
  f.write(r.hint);
  final sn = snap.{{layer "snt"}}take(f);
  f.write(r.body);
  final m = Meta(group: r.group);
  m.setX('k', r.xval);
  sn.{{layer "sns"}}set(m);
  sn.{{layer "snr"}}report(out, 'k');
}

/// fsMount mounts two file systems, sets the same extended attribute of a file in each, and reports the one at the root. A third is
/// mounted at a point that the client sends, and a value that is replaced, and one that is written after its report, are reported too.
void fsMount() {
  {{probe}}
  final out = Effects();
  final r = {{layer "fm"}}feed(wire([request()]))[0];
  final t = mount.Table();
  final a = mount.newFS();
  final b = mount.newFS();
  a.create('a.txt', Meta(owner: 'root', group: 'wheel', mode: '0644'));
  b.create('a.txt', Meta(owner: 'root', group: 'wheel', mode: '0644'));
  t.mount('/', a);
  t.mount('/scratch', b);
  t.{{layer "msx"}}setX('/', 'a.txt', 'tag', r.xval);
  t.setX('/scratch', 'a.txt', 'tag', r.hint);
  t.{{layer "mrp"}}report(out, '/', 'a.txt', 'tag');
  final c = mount.newFS();
  c.create('a.txt', meta());
  t.mount(r.mpoint, c);
  t.{{layer "mrp2"}}report(out, r.mpoint, 'a.txt', 'tag');
  t.setX('/', 'a.txt', 'tmp', r.user);
  if (t.find('/') != null) {
    t.setX('/', 'a.txt', 'tmp', 'x');
  }
  t.report(out, '/', 'a.txt', 'tmp');
  t.report(out, '/', 'a.txt', 'late');
  if (t.find('/') != null) {
    t.setX('/', 'a.txt', 'late', r.cwd);
  }
}

/// fsMiss sets two attributes by the names that the client sends: the first is one of the attributes, the second is not, and reads both. A
/// group is replaced before it is read, and note writes fields of the request to the sinks that no other scenario gives them.
void fsMiss() {
  {{probe}}
  final out = Effects();
  final r = {{layer "fx"}}feed(wire([request()]))[0];
  final m = Meta();
  m.{{layer "mse"}}set(r.attr, r.owner);
  m.set(r.attr2, r.mode);
  out.{{layer "mst"}}stat(m.{{layer "mge"}}get(r.attr));
  out.stat(m.get(r.attr2));
  if (m.xattr.isNotEmpty) {
    out.stat(r.xkey);
  }
  m.set('group', r.group);
  m.set('group', 'wheel');
  out.stat(m.get('group'));
  {{layer "nt"}}note(out, r);
}

Meta meta() {
  {{probe}}
  return Meta(owner: 'root', group: 'wheel', mode: '0644');
}

/// Adds the file of a request to a root of its own and exports its name, its text and its hint.
void serve(Out out, Req q) {
  {{probe}}
  final root = tree.newDir('/');
  root.add(q.name, node.newFile(q.name, q.body, meta()));
  tree.{{layer "svh"}}head(root, out);
  final f = root.open(q.name);
  out.{{layer "svx"}}export(f!.{{layer "svr"}}read());
  out.{{layer "svq"}}export(q.hint);
}

String Function() mk(String s) {
  {{probe}}
  return () {
    {{probe}}
    return s;
  };
}

/// fsRename renames a file and writes the rename, states the flags that a client sends and an offset that the file's mode overwrites,
/// looks a name up twice, joins paths, reads two nodes through the interface, serves two requests, opens two handles and calls the
/// closures that a maker returns. A scratch copy of the root is never renamed.
void fsRename() {
  {{probe}}
  final out = Effects();
  final tmp = Scratch();
  final r = {{layer "fr"}}feed(wire([request()]))[0];
  final root = tree.newDir('/');
  final a = node.newFile('a', '', meta());
  root.add('a', a);
  root.add('b', node.newFile('b', '', meta()));
  final cp = tree.newDir('/');
  cp.add('a', node.newFile('a', '', meta()));
  final line = tree.{{layer "rrn"}}rename(root, 'a', r.newName);
  out.{{layer "rfd"}}feed(line);
  tree.{{layer "rhd"}}head(root, out);
  out.feed(tree.rename(root, 'zz', r.hint));
  tree.head(cp, tmp);
  final m1 = Meta();
  m1.{{layer "rms"}}set('mode', r.flags.toString());
  out.{{layer "rst"}}stat(m1.{{layer "rmg"}}get('mode'));
  final m2 = Meta();
  m2.set('mode', r.off.toString());
  if (root.entries().isNotEmpty) {
    m2.set('mode', '0600');
  }
  out.stat(m2.get('mode'));
  var s = r.off.toString();
  if (root.open('b') != null) {
    s = redact(s);
  }
  out.feed(s);
  tree.{{layer "rlk"}}lookup(root, 'zz', r.cwd, out);
  tree.lookup(root, 'b', r.target, out);
  final p1 = tree.{{layer "rj1"}}join(r.cwd, 'x');
  final p2 = tree.join('/', 'y');
  out.{{layer "rf8"}}feed(p1);
  out.du(p2);
  final p3 = tree.{{layer "rj3"}}join(r.user, 'u');
  final p4 = tree.join('/', 'v');
  out.{{layer "rf14"}}feed(p3);
  out.stat(p4);
  final c = root.open('b');
  final before = c!.read();
  c.write(r.newName);
  out.du(before);
  final l = node.newLink('l', r.target);
  final f = node.newFile('f', r.body, meta());
  final List<node.Node> ns = [f, l];
  out.{{layer "rf10"}}feed(ns[0].{{layer "rn0"}}read());
  ns[1].write(r.xval);
  out.{{layer "rdu"}}du(ns[1].{{layer "rn1"}}read());
  {{layer "rsv"}}serve(out, r);
  serve(tmp, Req(name: 'n2', body: 'b2', hint: 'h2'));
  final ha = handle.open(a, handle.Options());
  final cn = cp.open('a');
  final hb = handle.open(cn!, handle.Options());
  ha.{{layer "rho"}}setOwner(r.owner);
  ha.{{layer "rhc"}}close(out);
  tmp.export(hb.owner());
  final k1 = mk(r.owner);
  final k2 = mk(r.mode);
  final k3 = mk(r.group);
  final v = k1{{layer "rk1"}}();
  out.{{layer "rdk"}}du(v);
  k2.toString();
  k3.toString();
}

/// Writes fields of a request to the lines of an out.
void note(Out out, Req q) {
  {{probe}}
  out.{{layer "n1"}}feed(q.xkey);
  out.{{layer "n2"}}feed(q.xval);
  out.{{layer "n3"}}feed(q.label);
  out.{{layer "n4"}}err(q.quota);
  out.{{layer "n5"}}err(q.owner);
  out.{{layer "n6"}}du(q.slabel);
  out.{{layer "n7"}}du(q.name);
  out.{{layer "n8"}}journal(q.body);
  out.{{layer "n9"}}journal(q.mpoint);
  out.{{layer "n10"}}snap(q.target);
  out.{{layer "n11"}}mounts(q.name);
  out.{{layer "n12"}}mounts(q.group);
}

// the take runs the scenarios through a driver of its own; this makes the committed program a whole one
void main() {}
