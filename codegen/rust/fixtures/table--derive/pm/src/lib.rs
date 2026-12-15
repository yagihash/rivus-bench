use proc_macro::{TokenStream, TokenTree};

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

// The names of the variants: the identifiers in the braces of the enum.
fn variants(input: TokenStream) -> Vec<String> {
    let mut out = Vec::new();
    for tt in input {
        if let TokenTree::Group(g) = tt {
            for t in g.stream() {
                if let TokenTree::Ident(i) = t {
                    out.push(i.to_string());
                }
            }
        }
    }
    out
}

// names: the variants' names, lower-cased, in order.
#[proc_macro_derive(NamesInt)]
pub fn names_int(input: TokenStream) -> TokenStream {
    let n = name_of(input.clone());
    let list: Vec<String> = variants(input).iter().map(|v| format!("\"{}\"", v.to_lowercase())).collect();
    format!("impl {n} {{ fn names() -> &'static [&'static str] {{ let _a = crate::rt::p(\"fixture.rs:7:10 names\").guard(); &[{}] }} }}", list.join(", ")).parse().unwrap()
}

// names: the variants' names, lower-cased, in order.
#[proc_macro_derive(NamesString)]
pub fn names_string(input: TokenStream) -> TokenStream {
    let n = name_of(input.clone());
    let list: Vec<String> = variants(input).iter().map(|v| format!("\"{}\"", v.to_lowercase())).collect();
    format!("impl {n} {{ fn names() -> &'static [&'static str] {{ let _a = crate::rt::p(\"fixture.rs:33:10 names\").guard(); &[{}] }} }}", list.join(", ")).parse().unwrap()
}
