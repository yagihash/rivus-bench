// The requests of the scenarios and the feed that reads them back from a fake connection.
import 'fakes/net.dart';
import 'model.dart';

/// What a client sends: its fields are the sources.
Req request() {
  {{probe}}
  return Req(
    name: {{source "s-name"}}sourceString('s-name'),
    other: {{source "s-fname2"}}sourceString('s-fname2'),
    body: {{source "s-body"}}sourceString('s-body'),
    owner: {{source "s-owner"}}sourceString('s-owner'),
    group: {{source "s-group"}}sourceString('s-group'),
    mode: {{source "s-mode"}}sourceString('s-mode'),
    target: {{source "s-target"}}sourceString('s-target'),
    hint: {{source "s-hint"}}sourceString('s-hint'),
    xkey: {{source "s-xkey"}}sourceString('s-xkey'),
    xval: {{source "s-xval"}}sourceString('s-xval'),
    user: {{source "s-user"}}sourceString('s-user'),
    cwd: {{source "s-cwd"}}sourceString('s-cwd'),
    attr: 'owner',
    attr2: 'colour',
    newName: {{source "s-newname"}}sourceString('s-newname'),
    flags: {{source "s-flags"}}source('s-flags'),
    off: {{source "s-off"}}source('s-off'),
    mpoint: {{source "s-mpoint"}}sourceString('s-mpoint'),
    label: {{source "s-label"}}sourceString('s-label'),
    quota: {{source "s-quota"}}sourceString('s-quota'),
    slabel: {{source "s-slabel"}}sourceString('s-slabel'),
  );
}

/// Sends requests over a fake connection as frames: 1 name, 2 second name, 3 body, 4 owner, 5 group, 6 mode, 7 target, 8 hint, 9 key, 10 value, 11 user, 12 cwd, 13 and 14 the attribute names, 15 the new name, 16 flags, 17 offset, 18 mount point,
/// 19 label, 20 quota, 21 manifest label, and 0 to end a request.
Conn wire(List<Req> rs) {
  {{probe}}
  final c = Conn();
  for (final r in rs) {
    c.push(Frame(1, 0, r.name));
    c.push(Frame(2, 0, r.other));
    c.push(Frame(3, 0, r.body));
    c.push(Frame(4, 0, r.owner));
    c.push(Frame(5, 0, r.group));
    c.push(Frame(6, 0, r.mode));
    c.push(Frame(7, 0, r.target));
    c.push(Frame(8, 0, r.hint));
    c.push(Frame(9, 0, r.xkey));
    c.push(Frame(10, 0, r.xval));
    c.push(Frame(11, 0, r.user));
    c.push(Frame(12, 0, r.cwd));
    c.push(Frame(13, 0, r.attr));
    c.push(Frame(14, 0, r.attr2));
    c.push(Frame(15, 0, r.newName));
    c.push(Frame(16, r.flags, ''));
    c.push(Frame(17, r.off, ''));
    c.push(Frame(18, 0, r.mpoint));
    c.push(Frame(19, 0, r.label));
    c.push(Frame(20, 0, r.quota));
    c.push(Frame(21, 0, r.slabel));
    c.push(Frame(0, 0, ''));
  }
  return c;
}

/// Reads the requests back from the connection, in the order they were sent.
List<Req> feed(Conn c) {
  {{probe}}
  final rs = <Req>[];
  var r = Req();
  var f = c.read();
  while (f.kind >= 0) {
    switch (f.kind) {
      case 1:
        {{layer "fnm"}}r.name = f.text;
      case 2:
        {{layer "fot"}}r.other = f.text;
      case 3:
        {{layer "fbd"}}r.body = f.text;
      case 4:
        {{layer "fow"}}r.owner = f.text;
      case 5:
        {{layer "fgr"}}r.group = f.text;
      case 6:
        {{layer "fmo"}}r.mode = f.text;
      case 7:
        {{layer "ftg"}}r.target = f.text;
      case 8:
        {{layer "fhi"}}r.hint = f.text;
      case 9:
        {{layer "fxk"}}r.xkey = f.text;
      case 10:
        {{layer "fxv"}}r.xval = f.text;
      case 11:
        {{layer "fus"}}r.user = f.text;
      case 12:
        {{layer "fcw"}}r.cwd = f.text;
      case 13:
        r.attr = f.text;
      case 14:
        r.attr2 = f.text;
      case 15:
        {{layer "fnn"}}r.newName = f.text;
      case 16:
        {{layer "ffl"}}r.flags = f.n;
      case 17:
        {{layer "fof"}}r.off = f.n;
      case 18:
        {{layer "fmp"}}r.mpoint = f.text;
      case 19:
        {{layer "flb"}}r.label = f.text;
      case 20:
        {{layer "fqu"}}r.quota = f.text;
      case 21:
        {{layer "fsl"}}r.slabel = f.text;
      default:
        rs.add(r);
        r = Req();
    }
    f = c.read();
  }
  return rs;
}
