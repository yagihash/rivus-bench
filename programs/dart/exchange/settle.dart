// Nets the day: one amount for each account, its cash and its positions at the average price.
import 'ledger.dart';
import 'tape.dart';

/// What one account is worth at the end of the day.
class Statement {
  final String account;
  final int value;

  Statement(this.account, this.value);

  /// The statement as the settlement file holds it.
  String line(String day) {
    
    return '$day $account $value';
  }
}

/// The statements in the order of the accounts.
List<Statement> net(Ledger l, Tape tape) {
  
  final statements = <Statement>[];
  for (final account in l.accounts()) {
    var value = l.balance(account, cash);
    for (final symbol in tape.symbols()) {
      final held = l.balance(account, symbol);
      value += held * tape.average(symbol);
    }
    statements.add(Statement(account, value));
  }
  return statements;
}
