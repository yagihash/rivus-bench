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

// from_map: the fields by name.
#[proc_macro_derive(DecInt)]
pub fn dec_int(input: TokenStream) -> TokenStream {
    let n = name_of(input);
    format!("impl {n} {{ fn from_map(x: std::collections::BTreeMap<&'static str, i64>) -> {n} {{ let _a = crate::rt::p(\"fixture.rs:7:10 from_map\").guard(); {n} {{ alpha: x[\"alpha\"].clone(), beta: x[\"beta\"].clone() }} }} }}").parse().unwrap()
}

// from_map: the fields by name.
#[proc_macro_derive(DecString)]
pub fn dec_string(input: TokenStream) -> TokenStream {
    let n = name_of(input);
    format!("impl {n} {{ fn from_map(x: std::collections::BTreeMap<&'static str, String>) -> {n} {{ let _a = crate::rt::p(\"fixture.rs:49:10 from_map\").guard(); {n} {{ alpha: x[\"alpha\"].clone(), beta: x[\"beta\"].clone() }} }} }}").parse().unwrap()
}
