import 'fakes/box.dart';

class Tag {
  String toString() {
    {{probe}}
    return 'tag';
  }
}

int handle(int x) {
  {{probe}}
  return x + 1;
}

void reqOk() {
  {{probe}}
  final id = {{source "r-id"}}source('r-id');
  final name = {{source "r-name"}}sourceString('r-name');
  final k = {{source "r-k"}}source('r-k');
  final b = Box();
  b.put(id);
  final add = adder(0);
  final s = '${Tag()}';
  final v = {{layer "svc"}}handle(add{{layer "clo"}}(b.fetch()));
  {{sink "k-out"}}sink('k-out', v);
  {{sink "k-str"}}sinkString('k-str', name);
  if (k > 0) {
    {{sink "k-aud"}}sink('k-aud', 1);
  }
  if (false) {
    {{layer "dead"}}handle(0);
  }
}

// reqOw overwrites the value before the sink; req-ow's second source writes one constant on both arms.
void reqOw() {
  {{probe}}
  var id = {{source "r-id2"}}source('r-id2');
  id = 7 + id ~/ 1000000 * (id % 2); // 7 for the four sources, 8 for an odd probe source
  {{sink "k-ow"}}sink('k-ow', id);
  if ({{source "r-san"}}source('r-san') > 0) {
    {{sink "k-san"}}sink('k-san', 5);
  } else {
    sink('k-san', 5);
  }
}
