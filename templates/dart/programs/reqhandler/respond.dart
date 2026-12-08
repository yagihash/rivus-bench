import 'fakes/net.dart';
import 'service.dart';

/// Writes the status, the body and, if there is one, the pushed message to the connection.
void respond(Conn out, Result res) {
  {{probe}}
  out.write(Frame(3, res.status, ''));
  {{sink "k-status"}}sink('k-status', res.status);
  out.write(Frame(4, 0, res.body));
  {{sink "k-body"}}sinkString('k-body', res.body);
  if (res.push.isNotEmpty) {
    out.write(Frame(5, 0, res.push));
    {{sink "k-push"}}sinkString('k-push', res.push);
  }
}
