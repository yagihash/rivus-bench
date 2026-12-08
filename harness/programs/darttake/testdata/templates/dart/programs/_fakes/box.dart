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
