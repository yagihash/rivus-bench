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

// A method that returns the value of the struct.
#[proc_macro_derive(ThruInt)]
pub fn thru_int(input: TokenStream) -> TokenStream {
    let n = name_of(input);
    format!("impl {n} {{ fn thru(self) -> i64 {{ let _a = crate::rt::p(\"fixture.rs:7:10 thru\").guard(); self.0 }} }}").parse().unwrap()
}

// A method that returns the value of the struct.
#[proc_macro_derive(ThruString)]
pub fn thru_string(input: TokenStream) -> TokenStream {
    let n = name_of(input);
    format!("impl {n} {{ fn thru(self) -> String {{ let _a = crate::rt::p(\"fixture.rs:24:10 thru\").guard(); self.0 }} }}").parse().unwrap()
}
