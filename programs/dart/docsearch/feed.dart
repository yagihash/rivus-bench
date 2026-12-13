// The documents of the scenarios and the feed that reads them back from a fake connection.
import 'fakes/net.dart';
import 'model.dart';

String title() {
  
  return sourceString('s-title') + ' Guides';
}

String author() {
  
  return sourceString('s-author');
}

String fileName() {
  
  return sourceString('s-file') + '.txt';
}

/// The document of a scenario: its fields are the sources.
Doc article() {
  
  return Doc(
    title: title(),
    body: sourceString('s-body') + ' the engine',
    tags: ['docs', sourceString('s-tags')],
    author: author(),
    file: fileName(),
    lang: sourceString('s-lang'),
  );
}

/// A document that holds no source.
Doc note() {
  
  return Doc(title: 'Notes', body: 'to do', tags: ['docs'], author: 'nobody', file: 'note.txt');
}

/// The document that replaces the note in dsUpdate: its title and its author are sources.
Doc revision() {
  
  return Doc(title: title(), body: 'the engine', tags: ['docs'], author: author(), file: 'guides.txt');
}

/// The document of the mirror: no source reaches the replica.
Doc ghost() {
  
  return Doc(title: 'Ghost', body: 'the copy', tags: ['copy'], author: 'nobody', file: 'ghost.txt');
}

/// Sends documents over a fake connection as frames: 1 title, 2 body, 3 tag, 4 author, 5 file, 6 language hint, and 0 to end a document.
Conn wire(List<Doc> docs) {
  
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
  
  for (final t in tags) {
    c.push(Frame(3, 0, t));
  }
}

/// Reads the documents back from the connection, in the order they were sent.
List<Doc> feed(Conn c) {
  
  final docs = <Doc>[];
  var d = Doc();
  var f = c.read();
  while (f.kind >= 0) {
    switch (f.kind) {
      case 1:
        d.title = f.text;
      case 2:
        d.body = f.text;
      case 3:
        d.tags.add(f.text);
      case 4:
        d.author = f.text;
      case 5:
        d.file = f.text;
      case 6:
        d.lang = f.text;
      default:
        docs.add(d);
        d = Doc();
    }
    f = c.read();
  }
  return docs;
}
