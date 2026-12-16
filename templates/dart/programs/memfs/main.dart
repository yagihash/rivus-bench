// A small in-memory file system: a tree of directories that hold files and links, hard links that give one node two names, and open
// handles that write through to a node.
import 'effects.dart';
import 'feed.dart';
import 'handle.dart' as handle;
import 'journal.dart' as journal;
import 'model.dart';
import 'mount.dart' as mount;
import 'node.dart' as node;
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
}

/// fsWalk scans a directory of two files for the first, exports nothing else, and reads the first of two records of a journal.
void fsWalk() {
  {{probe}}
  final out = Effects();
  final r = {{layer "fk"}}feed(wire([request()]))[0];
  final d = tree.newDir('/');
  d.{{layer "wla"}}add('a.txt', node.newFile('a.txt', r.body, Meta(owner: 'root', group: 'wheel', mode: '0644')));
  d.add('b.txt', node.newFile('b.txt', r.hint, Meta(owner: 'root', group: 'wheel', mode: '0644')));
  tree.{{layer "wsc"}}scan(d, 'a.txt', out);
  final jr = journal.newDB();
  jr.{{layer "wj1"}}append(journal.Record('create', r.name));
  jr.append(journal.Record('create', r.other));
  final rec = jr.{{layer "wjn"}}next();
  out.{{layer "wjo"}}journal(rec.op + ' ' + rec.name);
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

/// fsMount mounts two file systems, sets the same extended attribute of a file in each, and reports the one at the root.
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
}

/// fsMiss sets two attributes by the names that the client sends: the first is one of the attributes, the second is not, and reads both.
void fsMiss() {
  {{probe}}
  final out = Effects();
  final r = {{layer "fx"}}feed(wire([request()]))[0];
  final m = Meta();
  m.{{layer "mse"}}set(r.attr, r.owner);
  m.set(r.attr2, r.mode);
  out.{{layer "mst"}}stat(m.{{layer "mge"}}get(r.attr));
  out.stat(m.get(r.attr2));
}
