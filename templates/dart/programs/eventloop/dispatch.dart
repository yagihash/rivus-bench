import 'queue.dart';
import 'types.dart';

/// The name of an event and the handler for it.
class Route {
  final String name;
  final Handler h;

  Route(this.name, this.h) {
    {{probe}}
  }
}

/// The routes are a list, not a map, so that the lookup has an order.
extension Lookup on List<Route> {
  /// The first route with the name, or null.
  Route? find(String name) {
    {{probe}}
    for (final r in this) {
      if (r.name == name) {
        return r;
      }
    }
    return null;
  }
}

/// Reads at most [bound] events from [q] and hands each to the first route with its name, or to the output as missed.
Future<void> run(Queue q, List<Route> t, int bound, Out out) async {
  {{probe}}
  for (var n = 0; n < bound; n++) {
    final ev = await q.{{layer "pull"}}next();
    if (ev == null) {
      break;
    }
    final r = t.find(ev.name);
    if (r == null) {
      out.miss(ev);
      continue;
    }
    r.h{{layer "route"}}(ev);
  }
}
