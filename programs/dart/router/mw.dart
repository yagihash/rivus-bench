import 'types.dart';

/// Wraps [h] in the middleware, the first of which is the outermost.
Handler chain(Handler h, List<Middleware> ms) {
  
  for (var i = ms.length - 1; i >= 0; i--) {
    h = ms[i](h);
  }
  return h;
}

/// The router matches the path against a table, in order: '/x' is exact, and '/x/:id' takes the rest of the path as the parameter id.
class Router {
  final List<(String, Handler)> routes = [];

  void add(String pat, Handler h) {
    
    routes.add((pat, h));
  }

    Handler get handler {
    
    return serve;
  }

  Resp serve(Ctx c, Req r) {
    
    for (final (pat, h) in routes) {
      final wild = pat.endsWith(':id');
      final pre = wild ? pat.substring(0, pat.length - 3) : pat;
      if (pat == r.path || wild && r.path.startsWith(pre)) {
        if (wild) {
          c.set('id', r.path.substring(pre.length));
        }
        return h(c, r);
      }
    }
    return Resp(404, 'no route');
  }
}

Resp handle(Handler h, Req r) {
  
  return h(Ctx(), r);
}

/// Hides a token: the log gets stars, whatever the token was.
String redact(String tok) {
  
  return '***';
}

/// The log writes the access line and the size of the response after the inner layers have answered.
Middleware logMw(Out out) {
  
  Handler wrap(Handler next) {
    
    Resp run(Ctx c, Req r) {
      
      final resp = next(c, r);
      final user = c.get('user');
      final tok = c.get('tok');
      out.log('${r.path} ${resp.status} $user ${redact(tok)}');
      out.metric(resp.text.length);
      return resp;
    }

    return run;
  }

  return wrap;
}

/// Auth lets the request through when [check] accepts its token; else it answers 401 itself and the inner layers never see the request.
Middleware authMw(Check check, Out out) {
  
  Handler wrap(Handler next) {
    
    Resp run(Ctx c, Req r) {
      
      if (!check(r.token)) {
        out.err('unauthorized: ${r.token} from ${r.header}');
        return Resp(401, 'denied');
      }
      c.set('user', r.header);
      c.set('tok', r.token);
      return next(c, r);
    }

    return run;
  }

  return wrap;
}

/// Limit refuses the request when the client has used its quota, and else adds what is left to the text of the response.
Middleware limitMw(int used, int max) {
  
  Handler wrap(Handler next) {
    
    Resp run(Ctx c, Req r) {
      
      if (used + 1 > max) {
        return Resp(429, 'slow down $used');
      }
      final resp = next(c, r);
      resp.text += ' left=${max - used}';
      return resp;
    }

    return run;
  }

  return wrap;
}

/// Recover answers 500 when an inner layer throws, and reports what was thrown.
Middleware recoverMw(Out out) {
  
  Handler wrap(Handler next) {
    
    Resp run(Ctx c, Req r) {
      
      try {
        return next(c, r);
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
  
  return true;
}

bool deny(String tok) {
  
  return false;
}

/// user answers /users/:id with the user of the request and the id; the body is echoed. A handler may fail, and then recover answers.
Resp user(Ctx c, Req r) {
  
  if (d()) {
    throw Failure(r.body);
  }
  final u = c.get('user');
  final id = c.get('id');
  return Resp(200, 'user $u id $id body ${r.body}');
}

/// health answers /health, and forgets who asked.
Resp health(Ctx c, Req r) {
  
  c.set('user', '-');
  return Resp(200, 'ok');
}

Router routes() {
  
  final r = Router();
  r.add('/health', health);
  r.add('/users/:id', user);
  return r;
}

Check pick(bool ok) {
  
  if (ok) {
    return allow;
  }
  return deny;
}

/// What a table handler writes.
class Box {
  String out = '';

  Box() {
    
  }
}

/// An element of a handler table: a name and a function value.
class Named {
  final String name;
  final void Function(Box b) run;

  Named(this.name, this.run) {
    
  }
}

/// Wraps the table's handlers in a middleware closure and returns the one called [name]; no such name gives a handler that does nothing.
void Function(Box) pickRun(List<Named> tab, String name) {
  
  void Function(Box) wrap(void Function(Box) next) {
    
    void inner(Box b) {
      
      next(b);
    }

    return inner;
  }

  for (var i = 0; i < tab.length; i++) {
    final e = tab[i];
    if (e.name == name) {
      return wrap(e.run);
    }
  }
  void none(Box b) {
    
    b.out = '';
  }

  return none;
}
