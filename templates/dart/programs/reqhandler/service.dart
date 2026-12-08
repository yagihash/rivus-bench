import 'fakes/fs.dart';
import 'repo.dart';
import 'types.dart';

/// What a service gives back to be answered.
class Result {
  final int status;
  final String body;
  final String push;

  Result(this.status, this.body, [this.push = '']) {
    {{probe}}
  }
}

/// What the entry talks to.
abstract class Service {
  Result handle(Request r);
}

/// The service that saves, or the one that answers from its cache when [cached] is set.
Service makeService(Repo repo, FS fs, bool cached) {
  {{probe}}
  return cached ? Cache() : Saver(repo, fs);
}

class Cache implements Service {
  @override
  Result handle(Request r) {
    {{probe}}
    return Result(200, 'cached ${r.id}');
  }
}

class Saver implements Service {
  final Repo repo;
  final FS fs;

  /// The notes of the request, read when the service first needs them.
  late final String notes = fs.readAll('notes');

  Saver(this.repo, this.fs) {
    {{probe}}
  }

  @override
  Result handle(Request r) {
    {{probe}}
    final it = r.item;
    it.note = notes;
    final row = repo.find(r.id);
    if (row != null) {
      final total = repo.{{layer "upd"}}update(row, it);
      return Result(200, 'updated $total', 'upd:${it.name}');
    }
    repo.{{layer "add"}}add(r.id, it);
    return Result(201, 'created ${r.id} ${noteClass(it.note)}', 'new:${it.name}:${it.note}');
  }
}

/// The class of a note: the notes that the service knows get the same class as the others.
String noteClass(String note) {
  {{probe}}
  return switch (note) {
    'urgent' || 'later' => 'std',
    _ => 'std',
  };
}
