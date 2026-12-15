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

// From<i64> for the struct, which calls the hand-written constructor.
#[proc_macro_derive(CallInt)]
pub fn call_int(input: TokenStream) -> TokenStream {
    let n = name_of(input);
    format!("impl From<i64> for {n} {{ fn from(v: i64) -> {n} {{ let _a = crate::rt::p(\"fixture.rs:12:10 from\").guard(); new_int(v) }} }}").parse().unwrap()
}

// From<String> for the struct, which calls the hand-written constructor.
#[proc_macro_derive(CallString)]
pub fn call_string(input: TokenStream) -> TokenStream {
    let n = name_of(input);
    format!("impl From<String> for {n} {{ fn from(v: String) -> {n} {{ let _a = crate::rt::p(\"fixture.rs:36:10 from\").guard(); new_string(v) }} }}").parse().unwrap()
}
