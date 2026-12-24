// functions: the table of the functions a formula may call.
use crate::value::Value;

pub fn lookup(name: &str) -> Option<fn(&[Value]) -> Value> {
    {{probe}}
    match name {
        "SUM" => Some(sum),
        "MIN" => Some(least),
        "MAX" => Some(most),
        "AVG" => Some(average),
        "COUNT" => Some(count),
        "IF" => Some(choose),
        "UPPER" => Some(upper),
        "LEN" => Some(length),
        _ => None,
    }
}

fn numbers(args: &[Value]) -> Vec<i64> {
    {{probe}}
    let mut out = Vec::new();
    for a in args {
        if let Value::Number(n) = a {
            out.push(*n);
        }
    }
    out
}

fn sum(args: &[Value]) -> Value {
    {{probe}}
    Value::num(numbers(args).iter().sum())
}

fn least(args: &[Value]) -> Value {
    {{probe}}
    Value::num(numbers(args).into_iter().min().unwrap_or(0))
}

fn most(args: &[Value]) -> Value {
    {{probe}}
    Value::num(numbers(args).into_iter().max().unwrap_or(0))
}

fn average(args: &[Value]) -> Value {
    {{probe}}
    let ns = numbers(args);
    if ns.is_empty() {
        return Value::fail("nothing to average");
    }
    let total: i64 = ns.iter().sum();
    Value::num(total / ns.len() as i64)
}

fn count(args: &[Value]) -> Value {
    {{probe}}
    Value::num(numbers(args).len() as i64)
}

fn choose(args: &[Value]) -> Value {
    {{probe}}
    if args.len() != 3 {
        return Value::fail("IF needs three arguments");
    }
    if matches!(args[0], Value::Number(n) if n != 0) {
        args[1].clone()
    } else {
        args[2].clone()
    }
}

fn upper(args: &[Value]) -> Value {
    {{probe}}
    if args.len() != 1 {
        return Value::fail("UPPER needs one argument");
    }
    Value::text(&args[0].show().to_uppercase())
}

fn length(args: &[Value]) -> Value {
    {{probe}}
    if args.len() != 1 {
        return Value::fail("LEN needs one argument");
    }
    Value::num(args[0].show().len() as i64)
}
