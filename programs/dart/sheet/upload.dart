// What the client sent with a file, and the frames that carry it.
import 'fakes/net.dart';

/// The lines of an uploaded file, and the settings it was saved with.
class Upload {
  final List<String> lines = [];
  String heading = '';
  String column = '';
  String currency = '';
  String footer = '';
  String alias = '';
  String wanted = '';
  int rate = 0;
}

/// Sends the file and its settings as frames over a fake connection.
Conn attach() {
  
  final conn = Conn();
  conn.push(Frame(1, 0, sourceString('s-line1')));
  conn.push(Frame(1, 0, sourceString('s-line2')));
  conn.push(Frame(1, 0, sourceString('s-line3')));
  conn.push(Frame(2, 0, sourceString('s-heading')));
  conn.push(Frame(3, 0, sourceString('s-column')));
  conn.push(Frame(4, 0, sourceString('s-currency')));
  conn.push(Frame(5, 0, sourceString('s-footer')));
  conn.push(Frame(6, 0, sourceString('s-alias')));
  conn.push(Frame(7, 0, sourceString('s-wanted')));
  conn.push(Frame(8, source('s-rate'), ''));
  return conn;
}

/// Reads the file and its settings back from the connection.
Upload unpack(Conn conn) {
  
  final upload = Upload();
  for (var m = conn.read(); m.kind >= 0; m = conn.read()) {
    switch (m.kind) {
      case 1:
        upload.lines.add(m.text);
      case 2:
        upload.heading = m.text;
      case 3:
        upload.column = m.text;
      case 4:
        upload.currency = m.text;
      case 5:
        upload.footer = m.text;
      case 6:
        upload.alias = m.text;
      case 7:
        upload.wanted = m.text;
      case 8:
        upload.rate = m.n;
    }
  }
  return upload;
}
