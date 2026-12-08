// Skeleton of the request handler (G15-DART-1 1/2): a request goes through a connection. The next change makes it the full program.
import 'fakes/net.dart';

void reqOk() {
  
  final c = Conn();
  c.push(Frame(1, source('r-id'), sourceString('r-name')));
  final f = c.read();
  sink('k-status', f.n);
  sinkString('k-name', f.text);
}
