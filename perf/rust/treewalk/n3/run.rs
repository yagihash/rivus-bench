pub const SOURCES_INT: i64 = 2;
pub const SOURCES_STRING: i64 = 2;

pub fn run_int() {
    let k0 = std::rc::Rc::new(crate::u0000::K0::default());
    let k1 = std::rc::Rc::new(crate::u0000::K1::default());
    let k2 = std::rc::Rc::new(crate::u0000::K2 { own: 12, ..Default::default() });
    let mut parts: Vec<std::rc::Rc<dyn crate::u0000::Part>> = Vec::new();
    parts.push(k0.clone());
    parts.push(k1.clone());
    parts.push(k2.clone());
    k0.link(&parts);
    k1.link(&parts);
    k2.link(&parts);
    parts[0].walk(0);
}

pub fn run_string() {
    let k0 = std::rc::Rc::new(crate::u0000::S_K0::default());
    let k1 = std::rc::Rc::new(crate::u0000::S_K1::default());
    let k2 = std::rc::Rc::new(crate::u0000::S_K2 { own: "12".to_string(), ..Default::default() });
    let mut parts: Vec<std::rc::Rc<dyn crate::u0000::S_Part>> = Vec::new();
    parts.push(k0.clone());
    parts.push(k1.clone());
    parts.push(k2.clone());
    k0.link(&parts);
    k1.link(&parts);
    k2.link(&parts);
    parts[0].walk(String::new());
}
