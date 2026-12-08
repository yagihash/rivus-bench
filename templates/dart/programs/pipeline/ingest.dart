// The first layer: a batch is a header frame, record frames and bonus frames, read until the connection has no more.
import 'fakes/net.dart';
import 'types.dart';

/// Reads a batch from [c]: null unless the first frame is the header. The ids count up from the number of the header, and every
/// record gets the text of the header as its tag.
Batch? ingest(Conn c) {
  {{probe}}
  final h = c.read();
  if (h.kind != 1) {
    return null;
  }
  final recs = <Rec>[];
  var bonus = 0;
  for (var f = c.read(); f.kind >= 0; f = c.read()) {
    if (f.kind == 2) {
      recs.add(Rec(h.n + recs.length, f.text, f.n, h.text));
    } else if (f.kind == 3) {
      bonus += f.n;
    }
  }
  return Batch(recs, bonus);
}
