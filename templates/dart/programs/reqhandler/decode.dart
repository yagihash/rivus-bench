import 'fakes/net.dart';
import 'types.dart';

/// Reads a header frame and a body frame from [c], and returns null unless both were there in that order.
Request? decode(Conn c) {
  {{probe}}
  final h = c.read();
  final b = c.read();
  if (h.kind != 1 || b.kind != 2) {
    return null;
  }
  return Request(h.n, h.text.trim(), Item(b.text, b.n, ''));
}
