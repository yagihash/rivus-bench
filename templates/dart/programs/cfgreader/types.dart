// The config reader's data: the tokens of the lexer, the entries and problems of the parser, and the config that the transforms build.

/// What a token is.
enum Kind { word, eq, end }

/// One token: its kind and its text.
class Token {
  final Kind kind;
  final String text;

  Token(this.kind, this.text) {
    {{probe}}
  }
}

/// One `key=value` line.
class Entry {
  final String key;
  final String value;

  Entry(this.key, this.value) {
    {{probe}}
  }

  /// The line of the entry in a file: the writer of the file calls it through the buffer.
  @override
  String toString() {
    {{probe}}
    return '$key=$value';
  }
}

/// A line that could not be read.
class Problem {
  final int line;
  final String text;

  Problem(this.line, this.text) {
    {{probe}}
  }

  /// The line of the error file: the interpolation calls it.
  @override
  String toString() {
    {{probe}}
    return 'line $line: bad $text';
  }
}

/// The entries of one config, in the order they were read.
class Config {
  final List<Entry> entries;

  Config(this.entries) {
    {{probe}}
  }

  /// The summary of the config, made when it is first asked for.
  late final String _summary = describe(entries);

  /// The summary line: read here, in the file of its initialiser.
  String get summary {
    {{probe}}
    return _summary;
  }

  /// The value of [key], or null.
  String? find(String key) {
    {{probe}}
    for (final e in entries) {
      if (e.key == key) {
        return e.value;
      }
    }
    return null;
  }

}

/// The keys of the entries and the class of the mode.
String describe(List<Entry> entries) {
  {{probe}}
  final keys = StringBuffer();
  String? mode;
  for (final e in entries) {
    keys.write('${e.key},');
    mode = e.key == 'mode' ? e.value : mode;
  }
  return '$keys${modeClass(mode)}';
}

/// The class of a mode: the modes that the reader knows get the same class as the others.
String modeClass(String? mode) {
  {{probe}}
  return switch (mode) {
    'fast' || 'slow' => 'std',
    _ => 'std',
  };
}
