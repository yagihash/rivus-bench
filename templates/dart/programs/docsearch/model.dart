// The types that every layer of docsearch shares: the documents that are indexed, the postings of the index, and the hits, queries and
// pages of the read side.

/// A document as the feed reads it. The index keeps all of it in its store; only the title and the author go into the snapshot's store
/// section.
class Doc {
  int id;
  String title;
  String body;
  List<String> tags;
  String author;
  String file;
  String lang;

  Doc({this.id = 0, this.title = '', this.body = '', List<String>? tags, this.author = '', this.file = '', this.lang = ''}) : tags = tags ?? [] {
    {{probe}}
  }

  /// A document with no field set: what a lookup of an unknown id gives.
  static final Doc empty = Doc();

  /// The same document with another id and, when [author] is given, another author. The tags are shared.
  Doc copy({int? id, String? author}) {
    {{probe}}
    return Doc(id: id ?? this.id, title: title, body: body, tags: tags, author: author ?? this.author, file: file, lang: lang);
  }
}

/// A posting says that a term occurs in a document, at these token positions.
class Posting {
  final int doc;
  final List<int> pos;

  Posting(this.doc, this.pos) {
    {{probe}}
  }
}

/// A hit is a document that matched a query, with its score and the stored fields that the page shows: the title, the author, the file
/// and the language hint with the words of the query highlighted, and the snippet of the body.
class Hit {
  final int doc;
  final int score;
  final String title;
  final String author;
  final String file;
  final String lang;
  final String snip;

  Hit(this.doc, this.score, this.title, this.author, this.file, this.lang, this.snip) {
    {{probe}}
  }
}

/// A search as a client sends it: the words, a filter on the author that drops its documents, the page size, the key to sort by, a boost
/// for the score, the tenant and the user who ask, the cursor of the page and a salt for the cache.
class Query {
  String text;
  String filter;
  int size;
  String sort;
  int boost;
  String tenant;
  String user;
  String cursor;
  int salt;

  Query({this.text = '', this.filter = '', this.size = 0, this.sort = '', this.boost = 0, this.tenant = '', this.user = '', this.cursor = '', this.salt = 0}) {
    {{probe}}
  }
}

/// One page of hits.
class Page {
  final List<Hit> hits;
  final int total;

  Page(this.hits, this.total) {
    {{probe}}
  }
}
