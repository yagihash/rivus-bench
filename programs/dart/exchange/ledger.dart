// The double-entry journal of the trades: what one account gives, another one gets.
import 'book.dart';

/// The asset that trades are paid in; every other asset is a symbol.
const cash = 'cash';

/// The account of the fees.
const _house = 'house-fee';

/// One line of the journal.
class Entry {
  final int seq;
  final String account;
  final String asset;
  final int amount;
  final String memo;

  Entry(this.seq, this.account, this.asset, this.amount, this.memo);
}

/// Keeps the balance of each account in each asset.
class Ledger {
  final Map<String, Map<String, int>> _balances = {};
  int _seq = 0;

  Entry _post(String account, String asset, int amount, String memo) {
    
    final held = _balances[account] ??= {};
    held[asset] = (held[asset] ?? 0) + amount;
    _seq++;
    return Entry(_seq, account, asset, amount, memo);
  }

  /// Books a trade between two orders: the asset against the cash, and a fee from each side.
  List<Entry> record(Order bought, Order sold, int price, int qty) {
    
    final total = price * qty;
    final fee = total ~/ 1000 + 1;
    return [
      _post(bought.account, cash, -total, bought.note),
      _post(sold.account, cash, total, sold.note),
      _post(bought.account, bought.symbol, qty, bought.note),
      _post(sold.account, sold.symbol, -qty, sold.note),
      _post(bought.account, cash, -fee, 'fee ${bought.ref}'),
      _post(sold.account, cash, -fee, 'fee ${sold.ref}'),
      _post(_house, cash, 2 * fee, 'fees'),
    ];
  }

  /// What the account holds of the asset.
  int balance(String account, String asset) {
    
    return _balances[account]?[asset] ?? 0;
  }

  /// The accounts that have traded, the fee account among them, in the order of their names.
  List<String> accounts() {
    
    return _balances.keys.toList()..sort();
  }
}
