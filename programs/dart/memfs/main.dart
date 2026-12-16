// A small in-memory file system: a tree of directories that hold files and links, hard links that give one node two names, and open
// handles that write through to a node.
import 'effects.dart';
import 'feed.dart';
import 'handle.dart' as handle;
import 'model.dart';
import 'node.dart' as node;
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
/// file to the scratch out, opens the first file to set its owner and group and closes it, and states an attribute that is set by name.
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
