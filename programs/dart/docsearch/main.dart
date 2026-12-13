// A small full-text search engine with two phases and state between them: documents are analysed into an inverted index (write), and the
// snapshot of the index is flushed when the scenario ends.
import 'effects.dart';
import 'feed.dart';
import 'index.dart';

/// dsIngest feeds the primary index a document with the sources and a note, and the mirror a ghost; both flush when it returns (the
/// mirror first). The switches of the index are off.
void dsIngest() {
  
  final ix = Index();
  ix.open(Effects(), Options(verbose: false, dump: false));
  try {
    final mx = Index();
    mx.open(Mirror(), Options());
    try {
      for (final d in feed(wire([article(), note()]))) {
        ix.add(d);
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
  
  final ix = Index();
  ix.open(Effects(), Options());
  try {
    final id = ix.add(note());
    for (final d in feed(wire([revision()]))) {
      ix.update(id, d);
    }
  } finally {
    ix.flush();
  }
}

/// dsDelete adds a note and the document, removes the document by its file name, and removes it again: the second time the file is
/// unknown.
void dsDelete() {
  
  final ix = Index();
  ix.open(Effects(), Options());
  try {
    ix.add(note());
    ix.add(article());
    ix.removeFile(fileName());
    ix.removeFile(fileName());
  } finally {
    ix.flush();
  }
}
