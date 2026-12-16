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
/// file to the scratch out, opens the first file to set its owner and group and closes it, and states an attribute that is set by name.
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
