// A router with a middleware chain: the request goes down through next, the response comes back up through the return values,
// and a per-request bag carries values between the layers.
import 'effects.dart';
import 'mw.dart';
import 'types.dart';

/// Builds the router and the chain, handles one request and writes the response.
void serve(bool ok, int used, Req req) {
  {{probe}}
  final e = Effects();
  final rtr = routes();
  final h = chain(rtr.handler, [recoverMw(e), logMw(e), authMw(pick(ok), e), limitMw(used, 100)]);
  final resp = handle(h, req);
  e.{{layer "write"}}respond(resp);
}

Req request(String path) {
  {{probe}}
  return Req(path, {{source "s-hdr"}}sourceString('s-hdr'), {{source "s-body"}}sourceString('s-body'), {{source "s-tok"}}sourceString('s-tok'));
}

/// rtOk is a user request that passes the auth and the limit.
void rtOk() {
  {{probe}}
  serve(true, 0, request('/users/${ {{source "s-id"}}sourceString('s-id')}'));
}

/// rtDeny is a user request that the auth refuses.
void rtDeny() {
  {{probe}}
  serve(false, 0, request('/users/7'));
}

/// rtLimit is a health request of a client whose quota is the source.
void rtLimit() {
  {{probe}}
  serve(true, {{source "s-n"}}source('s-n'), request('/health'));
}
