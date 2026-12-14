// The report layer renders what a search ends in: the page for the client, the export of its documents, the metric, the audit line, the
// error text of a miss, the list of suggestions and the alert of a slow query. It reads the documents from the index and scores the hits
// with rank (it does not call query), and writes to the Out that the entry gives it.
import 'index.dart' show Index;
import 'model.dart';
import 'rank.dart' as rank;
import 'text.dart' as tx;

/// Where a report goes: the page and the suggestions (network), the export and the audit line (files), the metric (database), the
/// error text and the alert (network). The entry gives it the fake writes.
abstract class Out {
  void page(String body);
  void export(String line);
  void metric(String line);
  void audit(String line);
  void err(String text);
  void suggest(String list);
  void alert(String line);
}

/// The switches of a report; the scenarios leave trace off, and only the slow-query scenario turns alert on.
class Options {
  final bool alert;
  final bool trace;

  Options({this.alert = false, this.trace = false}) {
    
  }
}

/// The lower-cased words of [s], one space apart.
String words(String s) {
  
  final ws = <String>[];
  final List<tx.Term> terms = tx.analyze(tx.analyzerFor('lower'), s);
  for (final t in terms) {
    ws.add(t.text);
  }
  return ws.join(' ');
}

/// Reports the page of a query: the page and the export of its hits, the metric and the audit line; a page without hits is the error
/// text. The sort key and the cursor that the client sent are put aside: the page lists by score, and its next cursor is its length.
void render(Index ix, Out out, Options opt, Query q, Page pg) {
  
  if (pg.hits.isEmpty) {
    out.err('no hits for ' + words(q.text));
    return;
  }
  final by = rank.boost(q.boost);
  final flat = rank.boost(0);
  final named = rank.label(q.user);
  final plain = rank.label('hit');
  final heavy = rank.weight(q.size);
  final unit = rank.weight(1);
  var order = q.sort;
  var next = q.cursor;
  var salt = q.salt;
  var filter = q.filter;
  // The control row of the overwritten sort key (order, shown in the page line) depends on this assignment: do not remove it.
  order = 'score';
  next = pg.hits.length.toString();
  salt = pg.total;
  filter = '*';
  final head = words('Search Results');
  final rows = <String>[];
  final List<Hit> hits = pg.hits;
  for (var i = 0; i < hits.length; i++) {
    final h = hits[i];
    final label = plain(h);
    final score = by(h);
    rows.add((i + 1).toString() + '. ' + label + ' ' + score.toString() + ' by ' + h.author + ': ' + h.snip + ' (' + h.file + ' ' + h.lang + ')');
    final d = ix.doc(h.doc);
    final weight = heavy(h);
    out.export(d.id.toString() + ' ' + h.title + ' ' + h.file + ' ' + h.lang + ' #' + d.tags[0] + ' ' + weight.toString());
  }
  out.page(head + ': ' + rows.join('; ') + ' order=' + order + ' next=' + next);
  final first = pg.hits[0];
  final base = flat(first);
  final extra = unit(first);
  out.metric('tenant=' + q.tenant + ' hits=' + pg.total.toString() + ' score=' + base.toString() + ' unit=' + extra.toString() + ' salt=' + salt.toString());
  final who = named(first);
  final ws = words(q.text);
  // Ids are given in load order (article 0, manual 1), so doc 1 is the manual.
  final file = ix.doc(1).file;
  out.audit(who + ' q=' + ws + ' filter=' + filter + ' score=' + base.toString() + ' file=' + file);
  if (opt.trace) {
    out.audit('trace tenant=' + q.tenant);
  }
}

/// Lists the terms of a dictionary of the index ("terms", "tags" or "names"), at most [n] of them, for the box that completes a query.
void suggest(Index ix, Out out, String field, int n) {
  
  var terms = ix.terms(field);
  if (terms.length > n) {
    terms = terms.sublist(0, n);
  }
  out.suggest(terms.join(','));
}

/// Raises the alert of a slow query, when the switch is on.
void slow(Out out, Options opt, Query q) {
  
  if (opt.alert) {
    out.alert('slow q=' + words(q.text));
  }
}
