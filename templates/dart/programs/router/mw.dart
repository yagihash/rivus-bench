import 'types.dart';

/// Wraps [h] in the middleware, the first of which is the outermost.
Handler chain(Handler h, List<Middleware> ms) {
  {{probe}}
  for (var i = ms.length - 1; i >= 0; i--) {
    h = ms[i]{{layer "wrap"}}(h);
  }
  return h;
}

/// The router matches the path against a table, in order: '/x' is exact, and '/x/:id' takes the rest of the path as the parameter id.
class Router {
  final List<(String, Handler)> routes = [];

  void add(String pat, Handler h) {
    {{probe}}
    routes.add((pat, h));
  }

    Handler get handler {
    {{probe}}
    return serve;
  }

  Resp serve(Ctx c, Req r) {
    {{probe}}
    for (final (pat, h) in routes) {
      final wild = pat.endsWith(':id');
      final pre = wild ? pat.substring(0, pat.length - 3) : pat;
      if (pat == r.path || wild && r.path.startsWith(pre)) {
        if (wild) {
          c.set('id', r.path.substring(pre.length));
        }
        return h{{layer "route"}}(c, r);
      }
    }
    return Resp(404, 'no route');
  }
}

Resp handle(Handler h, Req r) {
  {{probe}}
  return h(Ctx(), r);
}

/// Hides a token: the log gets stars, whatever the token was.
String redact(String tok) {
  {{probe}}
  return '***';
}

/// The log writes the access line and the size of the response after the inner layers have answered.
Middleware logMw(Out out) {
  {{probe}}
  Handler wrap(Handler next) {
    {{probe}}
    Resp run(Ctx c, Req r) {
      {{probe}}
      final resp = next{{layer "logn"}}{{layer "logr"}}(c, r);
      final user = c.{{layer "ulog"}}get('user');
      final tok = c.{{layer "tlog"}}get('tok');
      out.log('${r.path} ${resp.status} $user ${redact(tok)}');
      out.metric({{layer "size"}}resp.text.length);
      return resp;
    }

    return run;
  }

  return wrap;
}

/// Auth lets the request through when [check] accepts its token; else it answers 401 itself and the inner layers never see the request.
Middleware authMw(Check check, Out out) {
  {{probe}}
  Handler wrap(Handler next) {
    {{probe}}
    Resp run(Ctx c, Req r) {
      {{probe}}
      if (!{{layer "chk"}}check(r.token)) {
        out.err('unauthorized: ${r.token} from ${r.header}');
        return Resp(401, 'denied');
      }
      c.set('user', r.header);
      c.set('tok', r.token);
      return next{{layer "authn"}}(c, r);
    }

    return run;
  }

  return wrap;
}

/// Limit refuses the request when the client has used its quota, and else adds what is left to the text of the response.
Middleware limitMw(int used, int max) {
  {{probe}}
  Handler wrap(Handler next) {
    {{probe}}
    Resp run(Ctx c, Req r) {
      {{probe}}
      if (used + 1 > max) {
        return Resp(429, 'slow down $used');
      }
      final resp = next{{layer "limn"}}{{layer "limr"}}(c, r);
      resp.text += ' left=${max - used}';
      return resp;
    }

    return run;
  }

  return wrap;
}

/// Recover answers 500 when an inner layer throws, and reports what was thrown.
Middleware recoverMw(Out out) {
  {{probe}}
  Handler wrap(Handler next) {
    {{probe}}
    Resp run(Ctx c, Req r) {
      {{probe}}
      try {
        return next{{layer "recn"}}(c, r);
      } on Failure catch (f) {
        out.err('$f');
        return Resp(500, 'internal');
      }
    }

    return run;
  }

  return wrap;
}

bool allow(String tok) {
  {{probe}}
  return true;
}

bool deny(String tok) {
  {{probe}}
  return false;
}

/// user answers /users/:id with the user of the request and the id; the body is echoed. A handler may fail, and then recover answers.
Resp user(Ctx c, Req r) {
  {{probe}}
  if (d()) {
    throw Failure(r.body);
  }
  final u = c.get('user');
  final id = c.get('id');
  return Resp(200, 'user $u id $id body ${r.body}');
}

/// health answers /health, and forgets who asked.
Resp health(Ctx c, Req r) {
  {{probe}}
  c.set('user', '-');
  return Resp(200, 'ok');
}

Router routes() {
  {{probe}}
  final r = Router();
  r.add('/health', health);
  r.add('/users/:id', user);
  return r;
}

Check pick(bool ok) {
  {{probe}}
  if (ok) {
    return allow;
  }
  return deny;
}

/// What a table handler writes.
class Box {
  String out = '';

  Box() {
    {{probe}}
  }
}

/// An element of a handler table: a name and a function value.
class Named {
  final String name;
  final void Function(Box b) run;

  Named(this.name, this.run) {
    {{probe}}
  }
}

/// Wraps the table's handlers in a middleware closure and returns the one called [name]; no such name gives a handler that does nothing.
void Function(Box) pickRun(List<Named> tab, String name) {
  {{probe}}
  void Function(Box) wrap(void Function(Box) next) {
    {{probe}}
    void inner(Box b) {
      {{probe}}
      next{{layer "tnext"}}(b);
    }

    return inner;
  }

  for (var i = 0; i < tab.length; i++) {
    final e = {{layer "tget"}}tab[i];
    if (e.name == name) {
      return wrap(e.run);
    }
  }
  void none(Box b) {
    {{probe}}
    b.out = '';
  }

  return none;
}
