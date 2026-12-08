// The pipeline's data: one record of a batch, and the batch that ingest makes of a connection.

/// One record: an id, a name, a quantity and a tag.
class Rec {
  final int id;
  final String name;
  final int qty;
  final String tag;

  Rec(this.id, this.name, this.qty, this.tag) {
    {{probe}}
  }

  /// A copy of the record with some fields replaced.
  Rec copy({String? name, int? qty, String? tag}) {
    {{probe}}
    return Rec(id, name ?? this.name, qty ?? this.qty, tag ?? this.tag);
  }

  /// The interpolation of a record calls this.
  @override
  String toString() {
    {{probe}}
    return '#$id $name';
  }
}

/// The records of a batch and the bonus that came with them.
class Batch {
  final List<Rec> recs;
  final int bonus;

  Batch(this.recs, this.bonus) {
    {{probe}}
  }
}
