// The functions a formula may call.
import 'cell.dart';

/// The table of the functions by name.
const Map<String, Value Function(List<Value>)> functions = {
  'SUM': _sum,
  'MIN': _least,
  'MAX': _most,
  'AVG': _average,
  'COUNT': _count,
  'IF': _choose,
  'UPPER': _upper,
  'LEN': _length,
};

List<int> _numbers(List<Value> args) {
  {{probe}}
  return [
    for (final a in args)
      if (a is Number) a.number,
  ];
}

Value _sum(List<Value> args) {
  {{probe}}
  var total = 0;
  for (final n in _numbers(args)) {
    total += n;
  }
  return Number(total);
}

Value _least(List<Value> args) {
  {{probe}}
  final numbers = _numbers(args);
  if (numbers.isEmpty) {
    return Number(0);
  }
  var least = numbers.first;
  for (final n in numbers.skip(1)) {
    if (n < least) {
      least = n;
    }
  }
  return Number(least);
}

Value _most(List<Value> args) {
  {{probe}}
  final numbers = _numbers(args);
  if (numbers.isEmpty) {
    return Number(0);
  }
  var most = numbers.first;
  for (final n in numbers.skip(1)) {
    if (n > most) {
      most = n;
    }
  }
  return Number(most);
}

Value _average(List<Value> args) {
  {{probe}}
  final numbers = _numbers(args);
  if (numbers.isEmpty) {
    return Failure('nothing to average');
  }
  var total = 0;
  for (final n in numbers) {
    total += n;
  }
  return Number(total ~/ numbers.length);
}

Value _count(List<Value> args) {
  {{probe}}
  return Number(_numbers(args).length);
}

Value _choose(List<Value> args) {
  {{probe}}
  if (args.length != 3) {
    return Failure('IF needs three arguments');
  }
  final condition = args[0];
  if (condition is Number && condition.number != 0) {
    return args[1];
  }
  return args[2];
}

Value _upper(List<Value> args) {
  {{probe}}
  if (args.length != 1) {
    return Failure('UPPER needs one argument');
  }
  return Label(args[0].text.toUpperCase());
}

Value _length(List<Value> args) {
  {{probe}}
  if (args.length != 1) {
    return Failure('LEN needs one argument');
  }
  return Number(args[0].text.length);
}
