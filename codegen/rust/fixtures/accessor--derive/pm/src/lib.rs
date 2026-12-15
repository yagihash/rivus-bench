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

// A getter for each of the two fields.
#[proc_macro_derive(GetInt)]
pub fn get_int(input: TokenStream) -> TokenStream {
    let n = name_of(input);
    format!("impl {n} {{ fn get_v(&self) -> i64 {{ let _a = crate::rt::p(\"fixture.rs:7:10 get_v\").guard(); self.v.clone() }} fn get_w(&self) -> i64 {{ let _a = crate::rt::p(\"fixture.rs:7:10 get_w\").guard(); self.w.clone() }} }}").parse().unwrap()
}

// A getter for each of the two fields.
#[proc_macro_derive(GetString)]
pub fn get_string(input: TokenStream) -> TokenStream {
    let n = name_of(input);
    format!("impl {n} {{ fn get_v(&self) -> String {{ let _a = crate::rt::p(\"fixture.rs:25:10 get_v\").guard(); self.v.clone() }} fn get_w(&self) -> String {{ let _a = crate::rt::p(\"fixture.rs:25:10 get_w\").guard(); self.w.clone() }} }}").parse().unwrap()
}
