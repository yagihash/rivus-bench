// A stage of a pipeline: a function of one value, held in an object that is called like a function, and the stages of the batch pipeline.
import 'types.dart';

/// A stage over values of type T, built from a closure.
class Stage<T> {
  final String name;
  final T Function(T) fn;

  Stage(this.name, this.fn) {
    {{probe}}
  }

  /// Runs the closure. A stage is called as `s(v)`, which calls this.
  T call(T v) {
    {{probe}}
    return fn{{layer "body"}}(v);
  }

  /// A stage made of this one and [b]: the result of this one goes to [b].
  Stage<T> then(Stage<T> b) {
    {{probe}}
    final first = this;
    T both(T v) {
      {{probe}}
      return b{{layer "snd"}}(first{{layer "fst"}}(v));
    }

    return Stage<T>('$name+${b.name}', both);
  }
}

/// A list of stages that runs a value through all of them, in order.
class Pipe<T> {
  final List<Stage<T>> stages;

  Pipe(this.stages) {
    {{probe}}
  }

  /// Runs the stages in order over a value.
  T run(T v) {
    {{probe}}
    var cur = v;
    for (final s in stages) {
      cur = s{{layer "stg"}}(cur);
    }
    return cur;
  }
}

/// The stage that trims the name.
Stage<Rec> trimStage() {
  {{probe}}
  Rec trim(Rec r) {
    {{probe}}
    return r.copy(name: r.name.trim());
  }

  return Stage<Rec>('trim', trim);
}

/// The stage that appends [extra] to the tag.
Stage<Rec> markStage(String extra) {
  {{probe}}
  Rec mark(Rec r) {
    {{probe}}
    return r.copy(tag: '${r.tag}/$extra');
  }

  return Stage<Rec>('mark', mark);
}

/// The stage that doubles the quantity.
Stage<Rec> scaleStage() {
  {{probe}}
  Rec scale(Rec r) {
    {{probe}}
    return r.copy(qty: r.qty * 2);
  }

  return Stage<Rec>('scale', scale);
}

/// The stage that the bonus goes through.
Stage<int> bumpStage() {
  {{probe}}
  int bump(int v) {
    {{probe}}
    return v + 1;
  }

  return Stage<int>('bump', bump);
}
