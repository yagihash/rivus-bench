use proc_macro::{Delimiter, TokenStream, TokenTree};

// The name of the struct: the identifier after `struct`.
fn name_of(input: TokenStream) -> String {
    let mut after_struct = false;
    for tt in input {
        if let TokenTree::Ident(i) = tt {
            if after_struct {
                return i.to_string();
            }
            after_struct = i.to_string() == "struct";
        }
    }
    String::new()
}

// The number in `#[tag(N)]`: the literal inside the parentheses of the bracketed attribute that starts with `tag`.
fn tag_of(input: TokenStream) -> String {
    for tt in input {
        if let TokenTree::Group(g) = tt {
            if g.delimiter() != Delimiter::Bracket {
                continue;
            }
            let inner: Vec<TokenTree> = g.stream().into_iter().collect();
            if let (Some(TokenTree::Ident(i)), Some(TokenTree::Group(args))) = (inner.first(), inner.get(1)) {
                if i.to_string() == "tag" {
                    return args.stream().to_string();
                }
            }
        }
    }
    String::new()
}

#[proc_macro_derive(Tagged, attributes(tag))]
pub fn tagged(input: TokenStream) -> TokenStream {
    let tag = tag_of(input.clone());
    let mut out = String::from("impl ");
    out.push_str(&name_of(input));
    out.push_str(" { fn run(&self) -> i32 { step(");
    out.push_str(&tag);
    out.push_str(") } }");
    out.parse().unwrap()
}
