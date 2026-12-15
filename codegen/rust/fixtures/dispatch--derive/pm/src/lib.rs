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

// get: a match over the two names, each arm calling the hand-written getter.
#[proc_macro_derive(DispatchInt)]
pub fn dispatch_int(input: TokenStream) -> TokenStream {
    let n = name_of(input);
    format!("impl {n} {{ fn get(self, name: &str) -> i64 {{ let _a = crate::rt::p(\"fixture.rs:22:10 get\").guard(); match name {{ \"alpha\" => alpha_int(self.0), \"beta\" => beta_int(self.0), _ => panic!(\"no such name\") }} }} }}").parse().unwrap()
}

// get: a match over the two names, each arm calling the hand-written getter.
#[proc_macro_derive(DispatchString)]
pub fn dispatch_string(input: TokenStream) -> TokenStream {
    let n = name_of(input);
    format!("impl {n} {{ fn get(self, name: &str) -> String {{ let _a = crate::rt::p(\"fixture.rs:52:10 get\").guard(); match name {{ \"alpha\" => alpha_string(self.0), \"beta\" => beta_string(self.0), _ => panic!(\"no such name\") }} }} }}").parse().unwrap()
}
