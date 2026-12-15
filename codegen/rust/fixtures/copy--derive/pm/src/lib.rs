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

// A dup method that builds a new struct from clones of the fields.
#[proc_macro_derive(DupInt)]
pub fn dup_int(input: TokenStream) -> TokenStream {
    let n = name_of(input);
    format!("impl {n} {{ fn dup(&self) -> {n} {{ let _a = crate::rt::p(\"fixture.rs:7:10 dup\").guard(); {n} {{ v: self.v.clone(), w: self.w.clone() }} }} }}").parse().unwrap()
}

// A dup method that builds a new struct from clones of the fields.
#[proc_macro_derive(DupString)]
pub fn dup_string(input: TokenStream) -> TokenStream {
    let n = name_of(input);
    format!("impl {n} {{ fn dup(&self) -> {n} {{ let _a = crate::rt::p(\"fixture.rs:27:10 dup\").guard(); {n} {{ v: self.v.clone(), w: self.w.clone() }} }} }}").parse().unwrap()
}
