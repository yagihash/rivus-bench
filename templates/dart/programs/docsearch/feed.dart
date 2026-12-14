// The documents of the scenarios and the feed that reads them back from a fake connection.
import 'fakes/net.dart';
import 'model.dart';
import 'query.dart' show Pair;

String title() {
  {{probe}}
  return {{source "s-title"}}sourceString('s-title') + ' Guides';
}

String author() {
  {{probe}}
  return {{source "s-author"}}sourceString('s-author');
}

String fileName() {
  {{probe}}
  return {{source "s-file"}}sourceString('s-file') + '.txt';
}

/// The document of a scenario: its fields are the sources.
Doc article() {
  {{probe}}
  return Doc(
    title: title(),
    body: {{source "s-body"}}sourceString('s-body') + ' the engine',
    tags: ['docs', {{source "s-tags"}}sourceString('s-tags')],
    author: author(),
    file: fileName(),
    lang: {{source "s-lang"}}sourceString('s-lang'),
  );
}

/// A document that holds no source.
Doc note() {
  {{probe}}
  return Doc(title: 'Notes', body: 'to do', tags: ['docs'], author: 'nobody', file: 'note.txt');
}

/// The second document of the search scenarios: it holds no source.
Doc manual() {
  {{probe}}
  return Doc(title: 'Search Manual', body: 'the search engine', tags: ['docs'], author: 'nobody', file: 'manual.txt');
}

/// The third and fourth documents that match the search scenarios' query: they hold no source, and the query ranks them after the manual
/// and the article; a page of at most 3 hits leaves the faq out.
Doc primer() {
  {{probe}}
  return Doc(title: 'Search Engine Primer', body: 'the engine', tags: ['docs'], author: 'nobody', file: 'primer.txt');
}

Doc faq() {
  {{probe}}
  return Doc(title: 'Manual FAQ', body: 'to do', tags: ['docs'], author: 'nobody', file: 'faq.txt');
}

/// The query of a client: its words, filter, page size, sort key, boost and cursor are sources.
Query request() {
  {{probe}}
  return Query(
    text: {{source "s-query"}}sourceString('s-query') + ' guides manual "search engine"',
    filter: {{source "s-filter"}}sourceString('s-filter'),
    size: {{source "s-size"}}source('s-size'),
    sort: {{source "s-sort"}}sourceString('s-sort'),
    boost: {{source "s-boost"}}source('s-boost'),
    cursor: {{source "s-cursor"}}sourceString('s-cursor'),
  );
}

/// Adds who asks and the cache salt to a query: the tenant, the user and the salt are sources.
Query session(Query q) {
  {{probe}}
  q.tenant = {{source "s-tenant"}}sourceString('s-tenant');
  q.user = {{source "s-user"}}sourceString('s-user');
  q.salt = {{source "s-salt"}}source('s-salt');
  return q;
}

/// The synonym table of the search: a query word "manual" is searched with an entry that is a source.
List<Pair> synonyms() {
  {{probe}}
  return [Pair('manual', {{source "s-syn"}}sourceString('s-syn'))];
}

/// The document that replaces the note in dsUpdate: its title and its author are sources.
Doc revision() {
  {{probe}}
  return Doc(title: title(), body: 'the engine', tags: ['docs'], author: author(), file: 'guides.txt');
}

/// The document of the mirror: no source reaches the replica.
Doc ghost() {
  {{probe}}
  return Doc(title: 'Ghost', body: 'the copy', tags: ['copy'], author: 'nobody', file: 'ghost.txt');
}

/// Sends documents over a fake connection as frames: 1 title, 2 body, 3 tag, 4 author, 5 file, 6 language hint, and 0 to end a document.
Conn wire(List<Doc> docs) {
  {{probe}}
  final c = Conn();
  for (final d in docs) {
    c.push(Frame(1, 0, d.title));
    c.push(Frame(2, 0, d.body));
    tagFrames(c, d.tags);
    c.push(Frame(4, 0, d.author));
    c.push(Frame(5, 0, d.file));
    c.push(Frame(6, 0, d.lang));
    c.push(Frame(0, 0, ''));
  }
  return c;
}

void tagFrames(Conn c, List<String> tags) {
  {{probe}}
  for (final t in tags) {
    c.push(Frame(3, 0, t));
  }
}

/// Reads the documents back from the connection, in the order they were sent.
List<Doc> feed(Conn c) {
  {{probe}}
  final docs = <Doc>[];
  var d = Doc();
  var f = c.read();
  while (f.kind >= 0) {
    switch (f.kind) {
      case 1:
        {{layer "fst"}}d.title = f.text;
      case 2:
        {{layer "fsb"}}d.body = f.text;
      case 3:
        d.tags.add(f.text);
      case 4:
        {{layer "fsa"}}d.author = f.text;
      case 5:
        {{layer "fsf"}}d.file = f.text;
      case 6:
        {{layer "fsl"}}d.lang = f.text;
      default:
        docs.add(d);
        d = Doc();
    }
    f = c.read();
  }
  return docs;
}
