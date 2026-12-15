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

// Display for the struct, which writes its field by calling the field's own Display::fmt.
#[proc_macro_derive(ShowInt)]
pub fn show_int(input: TokenStream) -> TokenStream {
    let n = name_of(input);
    format!("impl std::fmt::Display for {n} {{ fn fmt(&self, f: &mut std::fmt::Formatter) -> std::fmt::Result {{ let _a = crate::rt::p(\"fixture.rs:16:10 fmt\").guard(); f.write_str(\"v=\")?; std::fmt::Display::fmt(&self.v, f) }} }}").parse().unwrap()
}

// Display for the struct, which writes its field by calling the field's own Display::fmt.
#[proc_macro_derive(ShowString)]
pub fn show_string(input: TokenStream) -> TokenStream {
    let n = name_of(input);
    format!("impl std::fmt::Display for {n} {{ fn fmt(&self, f: &mut std::fmt::Formatter) -> std::fmt::Result {{ let _a = crate::rt::p(\"fixture.rs:50:10 fmt\").guard(); f.write_str(\"v=\")?; std::fmt::Display::fmt(&self.v, f) }} }}").parse().unwrap()
}
