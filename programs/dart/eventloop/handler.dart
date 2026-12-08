import 'types.dart';

/// Counts the add events and sums their numbers.
class Adder {
  final Stats st;
  final Out out;

  Adder(this.st, this.out) {
    
  }

  /// Adds the number of the event to the total, and gives the count, the total and the number before this one to the output.
  void call(Event ev) {
    
    st.count++;
    st.total += ev.n;
    st.hist.add(ev.n);
    out.putNum('count', st.count);
    out.putNum('total', st.total);
    if (st.hist.length >= 2) {
      out.putNum('prev', st.hist[st.hist.length - 2]);
    }
  }
}

/// Keeps the message of the last note event and tells the output.
class Noter {
  final Stats st;
  final Out out;

  Noter(this.st, this.out) {
    
  }

  void call(Event ev) {
    
    st.last = ev.msg;
    out.putText('last', st.last);
  }
}

/// Keeps the message of the last note event and tells nobody.
class Quiet {
  final Stats st;

  Quiet(this.st) {
    
  }

  void call(Event ev) {
    
    st.last = ev.msg;
  }
}

/// Clears the counters.
class Reset {
  final Stats st;

  Reset(this.st) {
    
  }

  void call(Event ev) {
    
    st.count = 0;
    st.total = 0;
    st.hist.clear();
  }
}
