// A small full-text search engine with two phases and state between them: documents are analysed into an inverted index (write), and the
// snapshot of the index is flushed when the scenario ends.
import 'effects.dart';
import 'feed.dart';
import 'index.dart';
import 'model.dart';
import 'query.dart' as query;
import 'report.dart' as report;

/// dsIngest feeds the primary index a document with the sources and a note, and the mirror a ghost; both flush when it returns (the
/// mirror first). The switches of the index are off.
void dsIngest() {
  {{probe}}
  final ix = Index();
  ix.open(Effects(), Options(verbose: false, dump: false));
  try {
    final mx = Index();
    mx.open(Mirror(), Options());
    try {
      for (final d in {{layer "fd"}}feed(wire([article(), note()]))) {
        ix.{{layer "add"}}add(d);
      }
      mx.add(ghost());
    } finally {
      mx.flush();
    }
  } finally {
    ix.flush();
  }
}

/// dsUpdate indexes a note and then replaces it by a revision, whose title and author are sources.
void dsUpdate() {
  {{probe}}
  final ix = Index();
  ix.open(Effects(), Options());
  try {
    final id = ix.add(note());
    for (final d in {{layer "fu"}}feed(wire([revision()]))) {
      ix.{{layer "upd"}}update(id, d);
    }
  } finally {
    ix.flush();
  }
}

/// dsDelete adds a note and the document, removes the document by its file name, and removes it again: the second time the file is
/// unknown.
void dsDelete() {
  {{probe}}
  final ix = Index();
  ix.open(Effects(), Options());
  try {
    ix.add(note());
    ix.{{layer "addd"}}add(article());
    ix.removeFile(fileName());
    ix.{{layer "rmf"}}removeFile(fileName());
  } finally {
    ix.flush();
  }
}

/// Indexes the documents of the search scenarios; they come over the fake connection, like those of dsIngest.
void load(Index ix) {
  {{probe}}
  for (final d in {{layer "ld"}}feed(wire([article(), manual(), note(), primer(), faq()]))) {
    ix.{{layer "lda"}}add(d);
  }
}

/// Indexes the same documents with none that holds a source: the repeat scenario asks about the cache, not about the documents.
void loadPlain(Index ix) {
  {{probe}}
  for (final d in feed(wire([ghost(), manual(), note(), primer(), faq()]))) {
    ix.add(d);
  }
}

/// dsSearch runs one query of a client against the index, and the cache reports its key to the query log. The slow-query switch is off.
void dsSearch() {
  {{probe}}
  final ix = Index();
  ix.open(Muted(), Options());
  try {
    load(ix);
    final lg = Qlog();
    final c = query.Cache(lg.cacheKey);
    query.{{layer "se"}}search(ix, c, lg, query.Options(slow: false), session(request()), synonyms());
  } finally {
    ix.flush();
  }
}

/// dsRepeat asks one query twice of the primary tenant (the second answer is the cache's), and a constant query of the second tenant,
/// which has a cache and a log of its own.
void dsRepeat() {
  {{probe}}
  final ix = Index();
  ix.open(Muted(), Options());
  try {
    loadPlain(ix);
    final lg = Qlog();
    final lg2 = Quiet();
    final warm = query.Cache(lg.cacheKey);
    final cold = query.Cache(lg2.cacheKey);
    final q = session(Query(text: 'guides manual "search engine"', size: 5));
    query.{{layer "sr1"}}search(ix, warm, lg, query.Options(), q, const <query.Pair>[]);
    query.search(ix, warm, lg, query.Options(), q, const <query.Pair>[]);
    query.search(ix, cold, lg2, query.Options(), Query(text: 'search engine', size: 5, tenant: 'acme', user: 'guest'), const <query.Pair>[]);
  } finally {
    ix.flush();
  }
}

/// dsReport reports the page of one query of the primary tenant (the page, the export, the metric and the audit line), and of a constant
/// query of the second tenant, whose out keeps only the metric and the audit line. The trace switch is off.
void dsReport() {
  {{probe}}
  final ix = Index();
  ix.open(Muted(), Options());
  try {
    load(ix);
    final q = session(request());
    final lg = Silent();
    final pg = query.{{layer "rpsearch"}}search(ix, query.Cache(lg.cacheKey), lg, query.Options(), q, synonyms());
    report.{{layer "rprender"}}render(ix, Outbox(), report.Options(trace: false), q, pg);
    final second = Query(text: 'manual engine', size: 5, tenant: 'acme', user: 'guest');
    final pg2 = query.search(ix, query.Cache(lg.cacheKey), lg, query.Options(), second, const <query.Pair>[]);
    report.render(ix, Sidebox(), report.Options(), second, pg2);
  } finally {
    ix.flush();
  }
}

/// dsMiss asks an index with no document: the page is empty, and the report is the error text.
void dsMiss() {
  {{probe}}
  final ix = Index();
  ix.open(Muted(), Options());
  try {
    final q = session(request());
    final lg = Silent();
    final pg = query.search(ix, query.Cache(lg.cacheKey), lg, query.Options(), q, const <query.Pair>[]);
    report.{{layer "rpmiss"}}render(ix, Outbox(), report.Options(), q, pg);
  } finally {
    ix.flush();
  }
}

/// dsSuggest lists the terms of the primary index, and of the mirror, which holds only the ghost.
void dsSuggest() {
  {{probe}}
  final ix = Index();
  ix.open(Muted(), Options());
  try {
    load(ix);
    final mx = Index();
    mx.open(Muted(), Options());
    try {
      mx.add(ghost());
      report.{{layer "rpsg"}}suggest(ix, Outbox(), 'terms', 20);
      report.suggest(mx, Replica(), 'terms', 20);
    } finally {
      mx.flush();
    }
  } finally {
    ix.flush();
  }
}

/// dsSlow raises the alert of a slow query: the switch is on, and nothing else is run.
void dsSlow() {
  {{probe}}
  report.{{layer "rpslow"}}slow(Outbox(), report.Options(alert: true), session(request()));
}

// the take runs the scenarios through a driver of its own; this makes the committed program a whole one
void main() {}
