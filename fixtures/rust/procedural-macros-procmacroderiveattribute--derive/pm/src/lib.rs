use proc_macro::{TokenStream, TokenTree};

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

#[proc_macro_derive(Hello)]
pub fn hello(input: TokenStream) -> TokenStream {
    let mut out = String::from("impl ");
    out.push_str(&name_of(input));
    out.push_str(" { fn run(&self) -> i32 { step(2) } }");
    out.parse().unwrap()
}
