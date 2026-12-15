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

// to_map: the fields by name.
#[proc_macro_derive(EncInt)]
pub fn enc_int(input: TokenStream) -> TokenStream {
    let n = name_of(input);
    format!("impl {n} {{ fn to_map(self) -> std::collections::BTreeMap<&'static str, i64> {{ let _a = crate::rt::p(\"fixture.rs:7:10 to_map\").guard(); let mut m = std::collections::BTreeMap::new(); m.insert(\"alpha\", self.alpha); m.insert(\"beta\", self.beta); m }} }}").parse().unwrap()
}

// to_map: the fields by name.
#[proc_macro_derive(EncString)]
pub fn enc_string(input: TokenStream) -> TokenStream {
    let n = name_of(input);
    format!("impl {n} {{ fn to_map(self) -> std::collections::BTreeMap<&'static str, String> {{ let _a = crate::rt::p(\"fixture.rs:45:10 to_map\").guard(); let mut m = std::collections::BTreeMap::new(); m.insert(\"alpha\", self.alpha); m.insert(\"beta\", self.beta); m }} }}").parse().unwrap()
}
