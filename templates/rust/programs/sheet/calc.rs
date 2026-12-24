// calc: computes the value of a formula tree.
use crate::cell::Ref;
use crate::formula::Node;
use crate::functions;
use crate::value::Value;

/// Cells gives the current value of a cell.
pub trait Cells {
    fn at(&self, r: Ref) -> Value;
}

/// eval computes a node against the cells.
pub fn eval(node: &Node, cells: &dyn Cells) -> Value {
    {{probe}}
    match node {
        Node::Lit(value) => value.clone(),
        Node::Cell(r) => cells.{{layer "cat"}}at(*r),
        Node::Binary(op, left, right) => {
            let left = eval(left, cells);
            let right = eval(right, cells);
            {{layer "cbin"}}binary(*op, left, right)
        }
        Node::Call(name, args) => {{layer "ccall"}}call(name, args, cells),
        Node::Span(_) => Value::fail("range outside a function"),
    }
}

fn call(name: &str, args: &[Node], cells: &dyn Cells) -> Value {
    {{probe}}
    let Some(function) = functions::lookup(name) else {
        return Value::fail(&format!("no function {name}"));
    };
    let mut values = Vec::new();
    for a in args {
        if let Node::Span(range) = a {
            for r in range.refs() {
                values.push(cells.{{layer "cspan"}}at(r));
            }
            continue;
        }
        values.push({{layer "carg"}}eval(a, cells));
    }
    {{layer "cfn"}}function(&values)
}

fn binary(op: char, left: Value, right: Value) -> Value {
    {{probe}}
    if matches!(left, Value::Failure(_)) {
        return left;
    }
    if matches!(right, Value::Failure(_)) {
        return right;
    }
    if op == '&' {
        return Value::text(&(left.show() + &right.show()));
    }
    if matches!(left, Value::Text(_)) || matches!(right, Value::Text(_)) {
        if op == '=' {
            return Value::num(i64::from(left.show() == right.show()));
        }
        return Value::fail("not a number");
    }
    let (a, b) = (left.number(), right.number());
    let n = match op {
        '+' => a + b,
        '-' => a - b,
        '*' => a * b,
        '/' if b == 0 => return Value::fail("divide by zero"),
        '/' => a / b,
        '<' => i64::from(a < b),
        '>' => i64::from(a > b),
        _ => i64::from(a == b),
    };
    Value::num(n)
}
