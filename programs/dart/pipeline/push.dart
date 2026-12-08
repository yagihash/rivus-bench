// The last layer: the summary goes out on the fake network.
import 'aggregate.dart';
import 'fakes/net.dart';

/// Writes the sequence number, the total with the list of names, and the message to [net].
void push(Conn net, Summary s) {
  
  net.write(Frame(6, s.seq, ''));
  sink('k-seq', s.seq);
  net.write(Frame(7, s.total, s.line));
  sink('k-total', s.total);
  sinkString('k-names', s.line);
  net.write(Frame(8, s.lastQty, s.msg));
  sink('k-last', s.lastQty);
  sinkString('k-msg', s.msg);
}
