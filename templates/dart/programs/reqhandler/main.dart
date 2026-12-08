// Skeleton of the request handler (G15-DART-1 1/2): a request goes through a connection. The next change makes it the full program.
import 'fakes/net.dart';

void reqOk() {
  {{probe}}
  final c = Conn();
  c.push(Frame(1, {{source "r-id"}}source('r-id'), {{source "r-name"}}sourceString('r-name')));
  final f = c.read();
  {{sink "k-status"}}sink('k-status', f.n);
  {{sink "k-name"}}sinkString('k-name', f.text);
}
