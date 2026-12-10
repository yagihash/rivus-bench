// The router's data: a request, the response that the middleware rewrite on the way up, and the per-request bag.

/// A request: the path, a header, the body and an auth token.
class Req {
  final String path;
  final String header;
  final String body;
  final String token;

  Req(this.path, this.header, this.body, this.token) {
    {{probe}}
  }
}

/// What a handler gives back; the middleware change the text on the way up.
class Resp {
  final int status;
  String text;

  Resp(this.status, this.text) {
    {{probe}}
  }
}

/// What a failing handler throws; the interpolation of the failure calls toString.
class Failure {
  final String msg;

  Failure(this.msg) {
    {{probe}}
  }

  @override
  String toString() {
    {{probe}}
    return 'failed: $msg';
  }
}

/// Where the middleware report: the entry gives it the fake writes.
abstract class Out {
  void log(String line);
  void metric(int n);
  void err(String text);
}

class Slot {
  final String k;
  String v = '';

  Slot(this.k) {
    {{probe}}
  }
}

/// The per-request bag: read by key, created on first use, never iterated.
class Ctx {
  final List<Slot> slots = [];

  int _at(String k) {
    {{probe}}
    for (var i = 0; i < slots.length; i++) {
      if (slots[i].k == k) {
        return i;
      }
    }
    slots.add(Slot(k));
    return slots.length - 1;
  }

  void set(String k, String v) {
    {{probe}}
    final i = _at(k);
    {{layer "bset"}}slots[i].v = v;
  }

  String get(String k) {
    {{probe}}
    final i = _at(k);
    return {{layer "bget"}}slots[i].v;
  }
}

/// A handler answers a request; a middleware wraps one.
typedef Handler = Resp Function(Ctx c, Req r);
typedef Middleware = Handler Function(Handler next);

typedef Check = bool Function(String tok);
