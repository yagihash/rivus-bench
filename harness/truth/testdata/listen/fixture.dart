import 'dart:async';

Future<void> body(int v) async {}

Future<void> fixture() async {
  Future<void>? pending;
  final StreamController<int> ctl = StreamController<int>();
  final StreamSubscription<int> sub = ctl.stream.listen((int v) {
    pending = body(v);
  });
  final Future<void> done = sub.asFuture<void>();
  ctl.add(1);
  ctl.close();
  await done;
  await pending;
}
