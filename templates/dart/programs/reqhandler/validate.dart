import 'types.dart';

/// The reason a request is refused, with the answer that goes with it.
enum Refusal {
  zeroQty(422, 'zero quantity'),
  longTag(431, 'tag too long');

  final int status;
  final String text;

  const Refusal(this.status, this.text);
}

/// Checks a request: a zero quantity and a tag of more than six characters are refused.
Refusal? validate(Request r) {
  {{probe}}
  return switch (r) {
    Request(item: Item(qty: 0)) => Refusal.zeroQty,
    Request(tag: String t) when t.length > 6 => Refusal.longTag,
    _ => null,
  };
}
