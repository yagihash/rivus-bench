// A router with a middleware chain: the request goes down through next, the response comes back up through the return values,
// and a per-request bag carries values between the layers.
import 'effects.dart';
import 'mw.dart';
import 'types.dart';

/// Builds the router and the chain, handles one request and writes the response.
void serve(bool ok, int used, Req req) {
  
  final e = Effects();
  final rtr = routes();
  final h = chain(rtr.handler, [recoverMw(e), logMw(e), authMw(pick(ok), e), limitMw(used, 100)]);
  final resp = handle(h, req);
  e.respond(resp);
}

Req request(String path) {
  
  return Req(path, sourceString('s-hdr'), sourceString('s-body'), sourceString('s-tok'));
}

/// rtOk is a user request that passes the auth and the limit.
void rtOk() {
  
  serve(true, 0, request('/users/${ sourceString('s-id')}'));
}

/// rtDeny is a user request that the auth refuses.
void rtDeny() {
  
  serve(false, 0, request('/users/7'));
}

/// rtLimit is a health request of a client whose quota is the source.
void rtLimit() {
  
  serve(true, source('s-n'), request('/health'));
}

/// rtTable builds a table of two handlers that each write a captured value, and calls the one named 'hot' through the middleware closure.
void rtTable() {
  
  final hot = sourceString('s-hot');
  final cold = sourceString('s-cold');
  void hotRun(Box b) {
    
    b.out = hot;
  }

  void coldRun(Box b) {
    
    b.out = cold;
  }

  final tab = [Named('hot', hotRun), Named('cold', coldRun)];
  final b = Box();
  final run = pickRun(tab, 'hot');
  run(b);
  Effects().tab(b.out);
}

// the take runs the scenarios through a driver of its own; this makes the committed program a whole one
void main() {}
