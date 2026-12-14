// Box is a one-slot store: a value goes in by put and comes out by fetch.
class Box {
  int v = 0;

  void put(int x) {
    {{probe}}
    v = x;
  }

  int fetch() {
    {{probe}}
    return v;
  }
}

/// adder makes a closure with a parameter, in a library other than the one that calls it.
int Function(int) adder(int n) {
  {{probe}}
  return (int a) {
    {{probe}}
    return a + n;
  };
}
