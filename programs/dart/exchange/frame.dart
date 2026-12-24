// The framing of the binary protocol of the gateway. A frame is a length of two bytes, a type byte and a body of fixed-width
// fields: a text is padded with zero bytes, and a number is four bytes, big-endian.
import 'dart:typed_data';

/// One whole frame taken from the stream.
class Packet {
  final int type;
  final Uint8List body;

  Packet(this.type, this.body);
}

/// Puts frames together from chunks that may cut them anywhere.
class Reframer {
  final List<int> _buf = [];

  /// Takes the next chunk and returns the frames that are whole now.
  List<Packet> feed(List<int> chunk) {
    
    _buf.addAll(chunk);
    final frames = <Packet>[];
    while (_buf.length >= 3) {
      final size = (_buf[0] << 8) | _buf[1];
      if (size < 1 || _buf.length < 2 + size) {
        break;
      }
      final body = Uint8List.fromList(_buf.sublist(3, 2 + size));
      frames.add(Packet(_buf[2], body));
      _buf.removeRange(0, 2 + size);
    }
    return frames;
  }
}

/// Builds one frame.
class Encoder {
  final List<int> _body = [];

  void text(String s, int width) {
    
    final field = Uint8List(width);
    final n = s.length < width ? s.length : width;
    field.setRange(0, n, s.codeUnits);
    _body.addAll(field);
  }

  void num32(int v) {
    
    final field = ByteData(4)..setInt32(0, v);
    _body.addAll(field.buffer.asUint8List());
  }

  void char(int c) {
    
    _body.add(c);
  }

  Uint8List frame(int kind) {
    
    final head = ByteData(2)..setUint16(0, _body.length + 1);
    return Uint8List.fromList([...head.buffer.asUint8List(), kind, ..._body]);
  }
}

/// Reads the fields of a body in their order.
class Decoder {
  final Uint8List _body;
  int _off = 0;
  bool bad = false;

  Decoder(this._body);

  Uint8List take(int width) {
    
    if (_off + width > _body.length) {
      bad = true;
      return Uint8List(width);
    }
    final field = Uint8List.sublistView(_body, _off, _off + width);
    _off += width;
    return field;
  }

  String text(int width) {
    
    final field = take(width);
    var n = field.length;
    while (n > 0 && field[n - 1] == 0) {
      n--;
    }
    return String.fromCharCodes(field, 0, n);
  }

  int num32() {
    
    return ByteData.sublistView(take(4)).getInt32(0);
  }

  int char() {
    
    return take(1)[0];
  }
}
