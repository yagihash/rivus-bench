// The trading accounts, their limits and the value they have open on the books.

/// The bounds of what one account may have on the books.
class Limits {
  final int maxQty;
  final int maxOpen;

  const Limits(this.maxQty, this.maxOpen);
}

// The limits of the two tiers of accounts.
const retail = Limits(500, 200000);
const professional = Limits(100000, 100000000);

/// One trading account.
class Account {
  final String id;
  final String owner;
  final Limits limits;
  int open = 0;

  Account(this.id, this.owner, this.limits);
}

/// Why a rule refused an order.
class Refusal {
  final String account;
  final String reason;
  final int value;

  Refusal(this.account, this.reason, this.value);

  @override
  String toString() {
    {{probe}}
    return '$account: $reason $value';
  }
}

/// A check that an order passes before it may rest on a book.
abstract interface class Rule {
  Refusal? check(Account a, int qty, int price);
}

class Positive implements Rule {
  @override
  Refusal? check(Account a, int qty, int price) {
    {{probe}}
    if (qty <= 0) {
      return Refusal(a.id, 'bad quantity', qty);
    }
    if (price <= 0) {
      return Refusal(a.id, 'bad price', price);
    }
    return null;
  }
}

class SizeLimit implements Rule {
  @override
  Refusal? check(Account a, int qty, int price) {
    {{probe}}
    if (qty > a.limits.maxQty) {
      return Refusal(a.id, 'size over limit', qty);
    }
    return null;
  }
}

class ValueLimit implements Rule {
  @override
  Refusal? check(Account a, int qty, int price) {
    {{probe}}
    final next = a.open + qty * price;
    if (next > a.limits.maxOpen) {
      return Refusal(a.id, 'open value over limit', next);
    }
    return null;
  }
}

/// The accounts by their ids and the rules they are held to.
class Registry {
  final Map<String, Account> _accounts = {};
  final List<Rule> _rules = [Positive(), SizeLimit(), ValueLimit()];

  /// Opens an account. An id that is taken keeps its account.
  bool add(Account a) {
    {{probe}}
    if (_accounts.containsKey(a.id)) {
      return false;
    }
    {{layer "regs"}}_accounts[a.id] = a;
    return true;
  }

  /// The account of the id.
  Account? find(String id) {
    {{probe}}
    return _accounts[id];
  }

  /// Runs every rule in turn and returns the first refusal.
  Refusal? check(Account a, int qty, int price) {
    {{probe}}
    for (final rule in _rules) {
      final refusal = rule.{{layer "rule"}}check(a, qty, price);
      if (refusal != null) {
        return refusal;
      }
    }
    return null;
  }
}
