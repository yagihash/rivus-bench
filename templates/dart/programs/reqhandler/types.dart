// The request handler's data: the body of a request and the request itself, as the decoder makes them from the frames.

/// The body of a request.
class Item {
  String name;
  final int qty;
  String note;

  Item(this.name, this.qty, this.note) {
    {{probe}}
  }
}

/// What the decoder makes of the frames.
class Request {
  final int id;
  final String tag;
  final Item item;

  Request(this.id, this.tag, this.item) {
    {{probe}}
  }

  /// The request that stands for a frame that could not be decoded.
  Request.none() : id = 0, tag = '', item = Item('', 0, '') {
    {{probe}}
  }

  /// The text of the request in the audit line.
  String get who {
    {{probe}}
    return 'req $id tag=$tag';
  }

  /// The audit line writes a request with this: the interpolation calls it.
  @override
  String toString() {
    {{probe}}
    return who;
  }
}
