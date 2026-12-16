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
  
  final out = Effects();
  final r = feed(wire([request()]))[0];
  final root = tree.newDir('/');
  final mine = Meta(owner: r.owner, group: r.group, mode: '0644');
  root.add(r.name, node.newFile(r.name, r.body, mine));
  root.add(r.other, node.newFile(r.other, 'x', Meta(owner: 'root', group: 'wheel', mode: '0600')));
  root.add('lnk', node.newLink('lnk', r.target));
  tree.ls(root, out);
  tree.head(root, out);
  final file = root.open(r.name);
  out.export(file!.read());
  final lnk = root.open('lnk');
  out.stat(lnk!.read());
  final m = Meta();
  m.setGen('owner', r.owner);
  m.setGen('mode', r.mode);
  out.stat(m.getGen('owner'));
}

/// fsWrite fills the two files of the root with a text, exports the second one, fills a scratch directory twice and exports its first
/// file to the scratch out, opens the first file to set its owner and group and closes it, states an attribute that is set by name, exports
/// a group that is set by a generated dispatch, and replays a journal in a database and one in memory.
void fsWrite() {
  
  final out = Effects();
  final tmp = Scratch();
  final r = feed(wire([request()]))[0];
  final root = tree.newDir('/');
  final a = node.newFile('a.txt', '', Meta(owner: 'root', group: 'wheel', mode: '0644'));
  root.add('a.txt', a);
  root.add('b.txt', node.newFile('b.txt', '', Meta(owner: 'root', group: 'wheel', mode: '0644')));
  root.fill(r.body);
  final es = root.entries();
  out.export(es[1].node.read());
  final cp = tree.newDir('tmp');
  cp.add('d.txt', node.newFile('d.txt', '', Meta(owner: 'root', group: 'wheel', mode: '0644')));
  cp.fill(r.hint);
  cp.fill('clean');
  final cs = cp.entries();
  tmp.export(cs[0].node.read());
  final h = handle.open(a, handle.Options());
  h.setOwner(r.owner);
  h.setGroup(r.group);
  h.close(out);
  final m = Meta();
  m.set('owner', r.owner);
  m.set('mode', r.mode);
  out.stat(m.get('owner'));
  final g = Meta();
  g.setGen('group', r.group);
  g.setGen('grp2', r.xkey);
  out.export(g.getGen('group'));
  final jr = journal.newDB();
  jr.append(journal.Record('create', r.name));
  jr.replay(out);
  final mj = journal.newMem();
  mj.append(journal.Record('tmp', 'scratch'));
  mj.replay(tmp);
}

/// fsLink makes a hard link to a file and writes through it, opens the file and writes through the handle, and reads the file back through
/// its first name each time. A scratch copy of the same file is never written. The handle's trace switch is off.
void fsLink() {
  
  final out = Effects();
  final tmp = Scratch();
  final r = feed(wire([request()]))[0];
  final root = tree.newDir('/');
  root.add('a', node.newFile('a', '', Meta(owner: 'root', group: 'wheel', mode: '0644')));
  root.link('b', 'a');
  final b = root.open('b');
  b!.write(r.hint);
  final a = root.open('a');
  out.export(a!.read());
  final h = handle.open(a, handle.Options());
  h.write(r.body);
  out.export(a.read());
  h.setGroup(r.group);
  h.close(out);
  out.export(tree.join('/', r.name));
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
  
  final out = Effects();
  final r = feed(wire([request()]))[0];
  final m = Meta();
  m.setX(r.xkey, 'a');
  m.setX('zz', 'b');
  m.fillX(r.xval);
  out.stat(m.xPage());
  final tbl = handle.Table();
  tbl.slots[0] = handle.open(node.newFile('a', '', Meta(owner: 'root', group: 'wheel', mode: '0644')), handle.Options());
  tbl.slots[1] = handle.open(node.newFile('b', '', Meta(owner: 'root', group: 'wheel', mode: '0644')), handle.Options());
  tbl.slots[0]!.setOwner(r.user);
  tbl.slots[1]!.setOwner(r.cwd);
  tbl.slots[0]!.close(out);
}

/// fsWalk scans a directory of two files for the first, exports nothing else, and reads the first of two records of a journal.
void fsWalk() {
  
  final out = Effects();
  final r = feed(wire([request()]))[0];
  final d = tree.newDir('/');
  d.add('a.txt', node.newFile('a.txt', r.body, Meta(owner: 'root', group: 'wheel', mode: '0644')));
  d.add('b.txt', node.newFile('b.txt', r.hint, Meta(owner: 'root', group: 'wheel', mode: '0644')));
  tree.scan(d, 'a.txt', out);
  final jr = journal.newDB();
  jr.append(journal.Record('create', r.name));
  jr.append(journal.Record('create', r.other));
  final rec = jr.next();
  out.journal(rec.op + ' ' + rec.name);
}

/// fsSnap snapshots a file whose text is a hint, writes the file afterwards, replaces the attributes of the snapshot by a value that holds
/// an extended attribute and the group, and reports the snapshot.
void fsSnap() {
  
  final out = Effects();
  final r = feed(wire([request()]))[0];
  final f = node.newFile('a.txt', '', Meta(owner: 'root', group: 'wheel', mode: '0644', xattr: {'k': 'init'}));
  f.write(r.hint);
  final sn = snap.take(f);
  f.write(r.body);
  final m = Meta(group: r.group);
  m.setX('k', r.xval);
  sn.set(m);
  sn.report(out, 'k');
}

/// fsMount mounts two file systems, sets the same extended attribute of a file in each, and reports the one at the root.
void fsMount() {
  
  final out = Effects();
  final r = feed(wire([request()]))[0];
  final t = mount.Table();
  final a = mount.newFS();
  final b = mount.newFS();
  a.create('a.txt', Meta(owner: 'root', group: 'wheel', mode: '0644'));
  b.create('a.txt', Meta(owner: 'root', group: 'wheel', mode: '0644'));
  t.mount('/', a);
  t.mount('/scratch', b);
  t.setX('/', 'a.txt', 'tag', r.xval);
  t.setX('/scratch', 'a.txt', 'tag', r.hint);
  t.report(out, '/', 'a.txt', 'tag');
}

/// fsMiss sets two attributes by the names that the client sends: the first is one of the attributes, the second is not, and reads both.
void fsMiss() {
  
  final out = Effects();
  final r = feed(wire([request()]))[0];
  final m = Meta();
  m.set(r.attr, r.owner);
  m.set(r.attr2, r.mode);
  out.stat(m.get(r.attr));
  out.stat(m.get(r.attr2));
}
