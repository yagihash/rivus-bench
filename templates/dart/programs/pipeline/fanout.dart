// The fan-out: every record goes to every receiver of a list, in the order of the list.
import 'types.dart';

/// Something that takes a record.
abstract class Receiver {
  void take(Rec r);
}

/// Sends each record to each receiver.
void fanout(List<Receiver> rxs, List<Rec> recs) {
  {{probe}}
  for (final r in recs) {
    for (final rx in rxs) {
      rx.{{layer "fan"}}take(r);
    }
  }
}
