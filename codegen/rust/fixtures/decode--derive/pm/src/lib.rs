use proc_macro::{Span, TokenStream, TokenTree};

// The name of the struct or enum: the identifier after "struct" or "enum".
fn name_of(input: TokenStream) -> String {
    let mut after_keyword = false;
    for tt in input {
        if let TokenTree::Ident(i) = tt {
            if after_keyword {
                return i.to_string();
            }
            after_keyword = matches!(i.to_string().as_str(), "struct" | "enum");
        }
    }
    String::new()
}

// The type of the first field: the one type of a tuple struct, or what follows the first colon of a struct with named fields.
#[allow(dead_code)]
fn ty_of(input: TokenStream) -> String {
    for tt in input {
        if let TokenTree::Group(g) = tt {
            let s = g.stream().to_string();
            return match s.split_once(':') {
                Some((_, t)) => t.split(',').next().unwrap_or("").trim().to_string(),
                None => s.trim().to_string(),
            };
        }
    }
    String::new()
}

// The probe of a function that the derive emits: its callee is the derive's name in the hand-written file. Every derive of the set stands in
// fixture.rs, so the probe names that file.
fn probe(name: &str) -> String {
    let s = Span::call_site();
    format!("let _a = crate::rt::p(\"fixture.rs:{}:{} {name}\").guard();", s.line(), s.column())
}

#[proc_macro_derive(Dec)]
pub fn dec(input: TokenStream) -> TokenStream {
    let n = name_of(input.clone());
    let t = ty_of(input);
    let cl = if t == "String" { ".clone()" } else { "" };
    format!("impl {n} {{ fn from_map(x: std::collections::BTreeMap<&'static str, {t}>) -> {n} {{ {} {n} {{ alpha: x[\"alpha\"]{cl}, beta: x[\"beta\"]{cl} }} }} }}", probe("from_map")).parse().unwrap()
}


