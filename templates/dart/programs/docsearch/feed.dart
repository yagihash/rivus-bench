// The documents of the scenarios and the feed that reads them back from a fake connection.
import 'fakes/net.dart';
import 'model.dart';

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
