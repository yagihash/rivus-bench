// The names that a user gives to ranges of cells.
import 'cell.dart';

/// The named ranges, in the order they were first defined.
class Names {
  final Map<String, Range> _areas = {};

  /// Gives a name to a range, and replaces the range of a name that is taken.
  void define(String name, Range area) {
    {{probe}}
    {{layer "nadd"}}_areas[name] = area;
  }

  /// The formula that applies a function to the named range, and null for a name that was not given.
  String? formula(String function, String name) {
    {{probe}}
    final area = _areas[name];
    if (area == null) {
      return null;
    }
    return '=$function(${area.from.name}:${area.to.name})';
  }

  /// Describes each name on a line of its own.
  String list() {
    {{probe}}
    return [
      for (final MapEntry(:key, :value) in _areas.entries) '$key = ${value.from.name}:${value.to.name}',
    ].join('\n');
  }
}
