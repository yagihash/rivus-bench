import 'types.dart';

/// Wraps [h] in the middleware: the first of them is the outermost.
Handler chain(Handler h, List<Middleware> ms) {
  
  for (var i = ms.length - 1; i >= 0; i--) {
    h = ms[i](h);
  }
  return h;
}

/// Hands an event with a number above [max] to [out] as rejected, and the others to the next handler.
class Guard {
  final Handler next;
  final int max;
  final Out out;

  Guard(this.next, this.max, this.out) {
    
  }

  void call(Event ev) {
    
    if (ev.n > max) {
      out.reject(ev);
      return;
    }
    next(ev);
  }
}

/// Strips the blanks of the message.
class Stripper {
  final Handler next;

  Stripper(this.next) {
    
  }

  void call(Event ev) {
    
    next(Event(ev.name, ev.n, ev.msg.trim()));
  }
}

/// Puts the tag and the text of the event, which the interpolation makes with toString, to the log and goes on.
class Logger {
  final Handler next;
  final Out out;

  Logger(this.next, this.out) {
    
  }

  void call(Event ev) {
    
    final text = '${ev.tag} $ev';
    out.logLine(text);
    next(ev);
  }
}

/// The middleware are closures over their settings: each takes a handler and gives the one that wraps it.
Middleware capAt(int max, Out out) {
  
  Handler wrap(Handler next) {
    
    return Guard(next, max, out).call;
  }

  return wrap;
}

Middleware trim() {
  
  Handler wrap(Handler next) {
    
    return Stripper(next).call;
  }

  return wrap;
}

Middleware logging(Out out) {
  
  Handler wrap(Handler next) {
    
    return Logger(next, out).call;
  }

  return wrap;
}
