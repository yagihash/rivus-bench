use std::any::Any;
use std::rc::Rc;

#[derive(Clone)]
pub enum Value {
    Nil,
    Int(i64),
    Str(String),
}

impl Value {
    pub fn int(&self) -> i64 {
        match self {
            Value::Int(v) => *v,
            _ => 0,
        }
    }

    pub fn string(&self) -> String {
        match self {
            Value::Str(v) => v.clone(),
            _ => String::new(),
        }
    }
}

pub trait Driver {
    fn store(&self, column: &str, v: Value) -> Value;
    fn join(&self, table: &str);
    fn first(&self, s: &Selector) -> Value;
}

pub struct Selector {
    pub table: &'static str,
    pub columns: Vec<&'static str>,
    pub args: Vec<Value>,
}

pub type Pred = Box<dyn Fn(&mut Selector)>;

pub fn eq(column: &'static str, v: Value) -> Pred {
    Box::new(move |s: &mut Selector| {
        s.columns.push(column);
        s.args.push(v.clone());
    })
}

pub struct Field {
    pub column: &'static str,
    pub value: Value,
}

pub struct Edge {
    pub table: &'static str,
}

pub struct Spec {
    pub table: &'static str,
    pub query: bool,
    pub fields: Vec<Field>,
    pub preds: Vec<Pred>,
    pub edges: Vec<Edge>,
}

pub trait Mutation {
    fn spec(&mut self) -> Spec;
}

pub trait Mutator {
    fn mutate(&self, m: &mut dyn Mutation) -> Box<dyn Any>;
}

impl<F: Fn(&mut dyn Mutation) -> Box<dyn Any>> Mutator for F {
    fn mutate(&self, m: &mut dyn Mutation) -> Box<dyn Any> {
        self(m)
    }
}

pub trait Querier {
    fn query(&self, s: &mut Spec) -> Box<dyn Any>;
}

impl<F: Fn(&mut Spec) -> Box<dyn Any>> Querier for F {
    fn query(&self, s: &mut Spec) -> Box<dyn Any> {
        self(s)
    }
}

pub type Hook = Box<dyn Fn(Box<dyn Mutator>) -> Box<dyn Mutator>>;

pub type Interceptor = Box<dyn Fn(Box<dyn Querier>) -> Box<dyn Querier>>;

pub struct Config {
    pub driver: Rc<dyn Driver>,
    pub hooks: Vec<Hook>,
    pub inters: Vec<Interceptor>,
}

pub fn with_hooks(exec: impl Fn(&mut dyn Mutation) -> Box<dyn Any> + 'static, hooks: &[Hook]) -> Box<dyn Mutator> {
    let mut next: Box<dyn Mutator> = Box::new(exec);
    for h in hooks.iter().rev() {
        next = h(next);
    }
    next
}

pub fn with_inters(q: impl Fn(&mut Spec) -> Box<dyn Any> + 'static, inters: &[Interceptor]) -> Box<dyn Querier> {
    let mut next: Box<dyn Querier> = Box::new(q);
    for i in inters.iter().rev() {
        next = i(next);
    }
    next
}

pub fn execute(d: &dyn Driver, s: &mut Spec) {
    let mut sel = Selector { table: s.table, columns: Vec::new(), args: Vec::new() };
    for p in &s.preds {
        p(&mut sel);
    }
    for e in &s.edges {
        d.join(e.table);
    }
    if s.query {
        s.fields[0].value = d.first(&sel);
    }
    for f in &mut s.fields {
        f.value = d.store(f.column, f.value.clone());
    }
}

#[derive(Clone)]
pub enum SValue {
    Nil,
    Int(i64),
    Str(String),
}

impl SValue {
    pub fn int(&self) -> i64 {
        match self {
            SValue::Int(v) => *v,
            _ => 0,
        }
    }

    pub fn string(&self) -> String {
        match self {
            SValue::Str(v) => v.clone(),
            _ => String::new(),
        }
    }
}

pub trait SDriver {
    fn store(&self, column: &str, v: SValue) -> SValue;
    fn join(&self, table: &str);
    fn first(&self, s: &SSelector) -> SValue;
}

pub struct SSelector {
    pub table: &'static str,
    pub columns: Vec<&'static str>,
    pub args: Vec<SValue>,
}

pub type SPred = Box<dyn Fn(&mut SSelector)>;

pub fn s_eq(column: &'static str, v: SValue) -> SPred {
    Box::new(move |s: &mut SSelector| {
        s.columns.push(column);
        s.args.push(v.clone());
    })
}

pub struct SField {
    pub column: &'static str,
    pub value: SValue,
}

pub struct SEdge {
    pub table: &'static str,
}

pub struct SSpec {
    pub table: &'static str,
    pub query: bool,
    pub fields: Vec<SField>,
    pub preds: Vec<SPred>,
    pub edges: Vec<SEdge>,
}

pub trait SMutation {
    fn spec(&mut self) -> SSpec;
}

pub trait SMutator {
    fn mutate(&self, m: &mut dyn SMutation) -> Box<dyn Any>;
}

impl<F: Fn(&mut dyn SMutation) -> Box<dyn Any>> SMutator for F {
    fn mutate(&self, m: &mut dyn SMutation) -> Box<dyn Any> {
        self(m)
    }
}

pub trait SQuerier {
    fn query(&self, s: &mut SSpec) -> Box<dyn Any>;
}

impl<F: Fn(&mut SSpec) -> Box<dyn Any>> SQuerier for F {
    fn query(&self, s: &mut SSpec) -> Box<dyn Any> {
        self(s)
    }
}

pub type SHook = Box<dyn Fn(Box<dyn SMutator>) -> Box<dyn SMutator>>;

pub type SInterceptor = Box<dyn Fn(Box<dyn SQuerier>) -> Box<dyn SQuerier>>;

pub struct SConfig {
    pub driver: Rc<dyn SDriver>,
    pub hooks: Vec<SHook>,
    pub inters: Vec<SInterceptor>,
}

pub fn s_with_hooks(exec: impl Fn(&mut dyn SMutation) -> Box<dyn Any> + 'static, hooks: &[SHook]) -> Box<dyn SMutator> {
    let mut next: Box<dyn SMutator> = Box::new(exec);
    for h in hooks.iter().rev() {
        next = h(next);
    }
    next
}

pub fn s_with_inters(q: impl Fn(&mut SSpec) -> Box<dyn Any> + 'static, inters: &[SInterceptor]) -> Box<dyn SQuerier> {
    let mut next: Box<dyn SQuerier> = Box::new(q);
    for i in inters.iter().rev() {
        next = i(next);
    }
    next
}

pub fn s_execute(d: &dyn SDriver, s: &mut SSpec) {
    let mut sel = SSelector { table: s.table, columns: Vec::new(), args: Vec::new() };
    for p in &s.preds {
        p(&mut sel);
    }
    for e in &s.edges {
        d.join(e.table);
    }
    if s.query {
        s.fields[0].value = d.first(&sel);
    }
    for f in &mut s.fields {
        f.value = d.store(f.column, f.value.clone());
    }
}

#[derive(Default)]
pub struct T0 {
    pub f0: i64,
    pub f1: i64,
    pub f2: i64,
    pub f3: i64,
}

impl T0 {
    fn assign(&mut self, fields: &[Field]) {
        for f in fields {
            match f.column {
                "f0" => self.f0 = f.value.int(),
                "f1" => self.f1 = f.value.int(),
                "f2" => self.f2 = f.value.int(),
                "f3" => self.f3 = f.value.int(),
                _ => {}
            }
        }
    }
}

#[derive(Default)]
pub struct T0Mutation {
    f0: Option<i64>,
    f1: Option<i64>,
    f2: Option<i64>,
    f3: Option<i64>,
    preds: Vec<Pred>,
}

impl Mutation for T0Mutation {
    fn spec(&mut self) -> Spec {
        let mut s = Spec { table: "t0", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![Edge { table: "t1" }] };
        if let Some(v) = self.f0.clone() {
            s.fields.push(Field { column: "f0", value: Value::Int(v) });
        }
        if let Some(v) = self.f1.clone() {
            s.fields.push(Field { column: "f1", value: Value::Int(v) });
        }
        if let Some(v) = self.f2.clone() {
            s.fields.push(Field { column: "f2", value: Value::Int(v) });
        }
        if let Some(v) = self.f3.clone() {
            s.fields.push(Field { column: "f3", value: Value::Int(v) });
        }
        s
    }
}

pub struct T0Create<'a> {
    cfg: &'a Config,
    m: T0Mutation,
}

impl<'a> T0Create<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T0Create { cfg, m: Default::default() }
    }

    pub fn set_f0(mut self, v: i64) -> Self {
        self.m.f0 = Some(v);
        self
    }

    pub fn set_f1(mut self, v: i64) -> Self {
        self.m.f1 = Some(v);
        self
    }

    pub fn set_f2(mut self, v: i64) -> Self {
        self.m.f2 = Some(v);
        self
    }

    pub fn set_f3(mut self, v: i64) -> Self {
        self.m.f3 = Some(v);
        self
    }

    pub fn save(mut self) -> T0 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T0::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T0>().unwrap()
    }
}

pub struct T0Update<'a> {
    cfg: &'a Config,
    m: T0Mutation,
}

impl<'a> T0Update<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T0Update { cfg, m: Default::default() }
    }

    pub fn where_(mut self, p: Pred) -> Self {
        self.m.preds.push(p);
        self
    }

    pub fn set_f0(mut self, v: i64) -> Self {
        self.m.f0 = Some(v);
        self
    }

    pub fn set_f1(mut self, v: i64) -> Self {
        self.m.f1 = Some(v);
        self
    }

    pub fn set_f2(mut self, v: i64) -> Self {
        self.m.f2 = Some(v);
        self
    }

    pub fn set_f3(mut self, v: i64) -> Self {
        self.m.f3 = Some(v);
        self
    }

    pub fn save(mut self) -> T0 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T0::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T0>().unwrap()
    }
}

pub struct T0Query<'a> {
    cfg: &'a Config,
    preds: Vec<Pred>,
}

impl<'a> T0Query<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T0Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: Pred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> T0 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut Spec| -> Box<dyn Any> {
            execute(&*d, s);
            let mut e = T0::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = Spec { table: "t0", query: true, fields: Vec::new(), preds: self.preds, edges: vec![Edge { table: "t1" }] };
        s.fields.push(Field { column: "f0", value: Value::Int(0) });
        s.fields.push(Field { column: "f1", value: Value::Int(0) });
        s.fields.push(Field { column: "f2", value: Value::Int(0) });
        s.fields.push(Field { column: "f3", value: Value::Int(0) });
        *with_inters(run, &self.cfg.inters).query(&mut s).downcast::<T0>().unwrap()
    }
}

#[derive(Default)]
pub struct ST0 {
    pub f0: String,
    pub f1: String,
    pub f2: String,
    pub f3: String,
}

impl ST0 {
    fn assign(&mut self, fields: &[SField]) {
        for f in fields {
            match f.column {
                "f0" => self.f0 = f.value.string(),
                "f1" => self.f1 = f.value.string(),
                "f2" => self.f2 = f.value.string(),
                "f3" => self.f3 = f.value.string(),
                _ => {}
            }
        }
    }
}

#[derive(Default)]
pub struct ST0Mutation {
    f0: Option<String>,
    f1: Option<String>,
    f2: Option<String>,
    f3: Option<String>,
    preds: Vec<SPred>,
}

impl SMutation for ST0Mutation {
    fn spec(&mut self) -> SSpec {
        let mut s = SSpec { table: "t0", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![SEdge { table: "t1" }] };
        if let Some(v) = self.f0.clone() {
            s.fields.push(SField { column: "f0", value: SValue::Str(v) });
        }
        if let Some(v) = self.f1.clone() {
            s.fields.push(SField { column: "f1", value: SValue::Str(v) });
        }
        if let Some(v) = self.f2.clone() {
            s.fields.push(SField { column: "f2", value: SValue::Str(v) });
        }
        if let Some(v) = self.f3.clone() {
            s.fields.push(SField { column: "f3", value: SValue::Str(v) });
        }
        s
    }
}

pub struct ST0Create<'a> {
    cfg: &'a SConfig,
    m: ST0Mutation,
}

impl<'a> ST0Create<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST0Create { cfg, m: Default::default() }
    }

    pub fn set_f0(mut self, v: String) -> Self {
        self.m.f0 = Some(v);
        self
    }

    pub fn set_f1(mut self, v: String) -> Self {
        self.m.f1 = Some(v);
        self
    }

    pub fn set_f2(mut self, v: String) -> Self {
        self.m.f2 = Some(v);
        self
    }

    pub fn set_f3(mut self, v: String) -> Self {
        self.m.f3 = Some(v);
        self
    }

    pub fn save(mut self) -> ST0 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST0::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST0>().unwrap()
    }
}

pub struct ST0Update<'a> {
    cfg: &'a SConfig,
    m: ST0Mutation,
}

impl<'a> ST0Update<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST0Update { cfg, m: Default::default() }
    }

    pub fn where_(mut self, p: SPred) -> Self {
        self.m.preds.push(p);
        self
    }

    pub fn set_f0(mut self, v: String) -> Self {
        self.m.f0 = Some(v);
        self
    }

    pub fn set_f1(mut self, v: String) -> Self {
        self.m.f1 = Some(v);
        self
    }

    pub fn set_f2(mut self, v: String) -> Self {
        self.m.f2 = Some(v);
        self
    }

    pub fn set_f3(mut self, v: String) -> Self {
        self.m.f3 = Some(v);
        self
    }

    pub fn save(mut self) -> ST0 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST0::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST0>().unwrap()
    }
}

pub struct ST0Query<'a> {
    cfg: &'a SConfig,
    preds: Vec<SPred>,
}

impl<'a> ST0Query<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST0Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: SPred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> ST0 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut SSpec| -> Box<dyn Any> {
            s_execute(&*d, s);
            let mut e = ST0::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = SSpec { table: "t0", query: true, fields: Vec::new(), preds: self.preds, edges: vec![SEdge { table: "t1" }] };
        s.fields.push(SField { column: "f0", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f1", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f2", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f3", value: SValue::Str(String::new()) });
        *s_with_inters(run, &self.cfg.inters).query(&mut s).downcast::<ST0>().unwrap()
    }
}

#[derive(Default)]
pub struct T1 {
    pub f0: i64,
    pub f1: i64,
    pub f2: i64,
    pub f3: i64,
}

impl T1 {
    fn assign(&mut self, fields: &[Field]) {
        for f in fields {
            match f.column {
                "f0" => self.f0 = f.value.int(),
                "f1" => self.f1 = f.value.int(),
                "f2" => self.f2 = f.value.int(),
                "f3" => self.f3 = f.value.int(),
                _ => {}
            }
        }
    }
}

#[derive(Default)]
pub struct T1Mutation {
    f0: Option<i64>,
    f1: Option<i64>,
    f2: Option<i64>,
    f3: Option<i64>,
    preds: Vec<Pred>,
}

impl Mutation for T1Mutation {
    fn spec(&mut self) -> Spec {
        let mut s = Spec { table: "t1", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![Edge { table: "t2" }] };
        if let Some(v) = self.f0.clone() {
            s.fields.push(Field { column: "f0", value: Value::Int(v) });
        }
        if let Some(v) = self.f1.clone() {
            s.fields.push(Field { column: "f1", value: Value::Int(v) });
        }
        if let Some(v) = self.f2.clone() {
            s.fields.push(Field { column: "f2", value: Value::Int(v) });
        }
        if let Some(v) = self.f3.clone() {
            s.fields.push(Field { column: "f3", value: Value::Int(v) });
        }
        s
    }
}

pub struct T1Create<'a> {
    cfg: &'a Config,
    m: T1Mutation,
}

impl<'a> T1Create<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T1Create { cfg, m: Default::default() }
    }

    pub fn set_f0(mut self, v: i64) -> Self {
        self.m.f0 = Some(v);
        self
    }

    pub fn set_f1(mut self, v: i64) -> Self {
        self.m.f1 = Some(v);
        self
    }

    pub fn set_f2(mut self, v: i64) -> Self {
        self.m.f2 = Some(v);
        self
    }

    pub fn set_f3(mut self, v: i64) -> Self {
        self.m.f3 = Some(v);
        self
    }

    pub fn save(mut self) -> T1 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T1::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T1>().unwrap()
    }
}

pub struct T1Update<'a> {
    cfg: &'a Config,
    m: T1Mutation,
}

impl<'a> T1Update<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T1Update { cfg, m: Default::default() }
    }

    pub fn where_(mut self, p: Pred) -> Self {
        self.m.preds.push(p);
        self
    }

    pub fn set_f0(mut self, v: i64) -> Self {
        self.m.f0 = Some(v);
        self
    }

    pub fn set_f1(mut self, v: i64) -> Self {
        self.m.f1 = Some(v);
        self
    }

    pub fn set_f2(mut self, v: i64) -> Self {
        self.m.f2 = Some(v);
        self
    }

    pub fn set_f3(mut self, v: i64) -> Self {
        self.m.f3 = Some(v);
        self
    }

    pub fn save(mut self) -> T1 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T1::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T1>().unwrap()
    }
}

pub struct T1Query<'a> {
    cfg: &'a Config,
    preds: Vec<Pred>,
}

impl<'a> T1Query<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T1Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: Pred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> T1 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut Spec| -> Box<dyn Any> {
            execute(&*d, s);
            let mut e = T1::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = Spec { table: "t1", query: true, fields: Vec::new(), preds: self.preds, edges: vec![Edge { table: "t2" }] };
        s.fields.push(Field { column: "f0", value: Value::Int(0) });
        s.fields.push(Field { column: "f1", value: Value::Int(0) });
        s.fields.push(Field { column: "f2", value: Value::Int(0) });
        s.fields.push(Field { column: "f3", value: Value::Int(0) });
        *with_inters(run, &self.cfg.inters).query(&mut s).downcast::<T1>().unwrap()
    }
}

#[derive(Default)]
pub struct ST1 {
    pub f0: String,
    pub f1: String,
    pub f2: String,
    pub f3: String,
}

impl ST1 {
    fn assign(&mut self, fields: &[SField]) {
        for f in fields {
            match f.column {
                "f0" => self.f0 = f.value.string(),
                "f1" => self.f1 = f.value.string(),
                "f2" => self.f2 = f.value.string(),
                "f3" => self.f3 = f.value.string(),
                _ => {}
            }
        }
    }
}

#[derive(Default)]
pub struct ST1Mutation {
    f0: Option<String>,
    f1: Option<String>,
    f2: Option<String>,
    f3: Option<String>,
    preds: Vec<SPred>,
}

impl SMutation for ST1Mutation {
    fn spec(&mut self) -> SSpec {
        let mut s = SSpec { table: "t1", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![SEdge { table: "t2" }] };
        if let Some(v) = self.f0.clone() {
            s.fields.push(SField { column: "f0", value: SValue::Str(v) });
        }
        if let Some(v) = self.f1.clone() {
            s.fields.push(SField { column: "f1", value: SValue::Str(v) });
        }
        if let Some(v) = self.f2.clone() {
            s.fields.push(SField { column: "f2", value: SValue::Str(v) });
        }
        if let Some(v) = self.f3.clone() {
            s.fields.push(SField { column: "f3", value: SValue::Str(v) });
        }
        s
    }
}

pub struct ST1Create<'a> {
    cfg: &'a SConfig,
    m: ST1Mutation,
}

impl<'a> ST1Create<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST1Create { cfg, m: Default::default() }
    }

    pub fn set_f0(mut self, v: String) -> Self {
        self.m.f0 = Some(v);
        self
    }

    pub fn set_f1(mut self, v: String) -> Self {
        self.m.f1 = Some(v);
        self
    }

    pub fn set_f2(mut self, v: String) -> Self {
        self.m.f2 = Some(v);
        self
    }

    pub fn set_f3(mut self, v: String) -> Self {
        self.m.f3 = Some(v);
        self
    }

    pub fn save(mut self) -> ST1 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST1::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST1>().unwrap()
    }
}

pub struct ST1Update<'a> {
    cfg: &'a SConfig,
    m: ST1Mutation,
}

impl<'a> ST1Update<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST1Update { cfg, m: Default::default() }
    }

    pub fn where_(mut self, p: SPred) -> Self {
        self.m.preds.push(p);
        self
    }

    pub fn set_f0(mut self, v: String) -> Self {
        self.m.f0 = Some(v);
        self
    }

    pub fn set_f1(mut self, v: String) -> Self {
        self.m.f1 = Some(v);
        self
    }

    pub fn set_f2(mut self, v: String) -> Self {
        self.m.f2 = Some(v);
        self
    }

    pub fn set_f3(mut self, v: String) -> Self {
        self.m.f3 = Some(v);
        self
    }

    pub fn save(mut self) -> ST1 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST1::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST1>().unwrap()
    }
}

pub struct ST1Query<'a> {
    cfg: &'a SConfig,
    preds: Vec<SPred>,
}

impl<'a> ST1Query<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST1Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: SPred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> ST1 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut SSpec| -> Box<dyn Any> {
            s_execute(&*d, s);
            let mut e = ST1::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = SSpec { table: "t1", query: true, fields: Vec::new(), preds: self.preds, edges: vec![SEdge { table: "t2" }] };
        s.fields.push(SField { column: "f0", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f1", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f2", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f3", value: SValue::Str(String::new()) });
        *s_with_inters(run, &self.cfg.inters).query(&mut s).downcast::<ST1>().unwrap()
    }
}

#[derive(Default)]
pub struct T2 {
    pub f0: i64,
    pub f1: i64,
    pub f2: i64,
    pub f3: i64,
}

impl T2 {
    fn assign(&mut self, fields: &[Field]) {
        for f in fields {
            match f.column {
                "f0" => self.f0 = f.value.int(),
                "f1" => self.f1 = f.value.int(),
                "f2" => self.f2 = f.value.int(),
                "f3" => self.f3 = f.value.int(),
                _ => {}
            }
        }
    }
}

#[derive(Default)]
pub struct T2Mutation {
    f0: Option<i64>,
    f1: Option<i64>,
    f2: Option<i64>,
    f3: Option<i64>,
    preds: Vec<Pred>,
}

impl Mutation for T2Mutation {
    fn spec(&mut self) -> Spec {
        let mut s = Spec { table: "t2", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![Edge { table: "t3" }] };
        if let Some(v) = self.f0.clone() {
            s.fields.push(Field { column: "f0", value: Value::Int(v) });
        }
        if let Some(v) = self.f1.clone() {
            s.fields.push(Field { column: "f1", value: Value::Int(v) });
        }
        if let Some(v) = self.f2.clone() {
            s.fields.push(Field { column: "f2", value: Value::Int(v) });
        }
        if let Some(v) = self.f3.clone() {
            s.fields.push(Field { column: "f3", value: Value::Int(v) });
        }
        s
    }
}

pub struct T2Create<'a> {
    cfg: &'a Config,
    m: T2Mutation,
}

impl<'a> T2Create<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T2Create { cfg, m: Default::default() }
    }

    pub fn set_f0(mut self, v: i64) -> Self {
        self.m.f0 = Some(v);
        self
    }

    pub fn set_f1(mut self, v: i64) -> Self {
        self.m.f1 = Some(v);
        self
    }

    pub fn set_f2(mut self, v: i64) -> Self {
        self.m.f2 = Some(v);
        self
    }

    pub fn set_f3(mut self, v: i64) -> Self {
        self.m.f3 = Some(v);
        self
    }

    pub fn save(mut self) -> T2 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T2::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T2>().unwrap()
    }
}

pub struct T2Update<'a> {
    cfg: &'a Config,
    m: T2Mutation,
}

impl<'a> T2Update<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T2Update { cfg, m: Default::default() }
    }

    pub fn where_(mut self, p: Pred) -> Self {
        self.m.preds.push(p);
        self
    }

    pub fn set_f0(mut self, v: i64) -> Self {
        self.m.f0 = Some(v);
        self
    }

    pub fn set_f1(mut self, v: i64) -> Self {
        self.m.f1 = Some(v);
        self
    }

    pub fn set_f2(mut self, v: i64) -> Self {
        self.m.f2 = Some(v);
        self
    }

    pub fn set_f3(mut self, v: i64) -> Self {
        self.m.f3 = Some(v);
        self
    }

    pub fn save(mut self) -> T2 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T2::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T2>().unwrap()
    }
}

pub struct T2Query<'a> {
    cfg: &'a Config,
    preds: Vec<Pred>,
}

impl<'a> T2Query<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T2Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: Pred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> T2 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut Spec| -> Box<dyn Any> {
            execute(&*d, s);
            let mut e = T2::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = Spec { table: "t2", query: true, fields: Vec::new(), preds: self.preds, edges: vec![Edge { table: "t3" }] };
        s.fields.push(Field { column: "f0", value: Value::Int(0) });
        s.fields.push(Field { column: "f1", value: Value::Int(0) });
        s.fields.push(Field { column: "f2", value: Value::Int(0) });
        s.fields.push(Field { column: "f3", value: Value::Int(0) });
        *with_inters(run, &self.cfg.inters).query(&mut s).downcast::<T2>().unwrap()
    }
}

#[derive(Default)]
pub struct ST2 {
    pub f0: String,
    pub f1: String,
    pub f2: String,
    pub f3: String,
}

impl ST2 {
    fn assign(&mut self, fields: &[SField]) {
        for f in fields {
            match f.column {
                "f0" => self.f0 = f.value.string(),
                "f1" => self.f1 = f.value.string(),
                "f2" => self.f2 = f.value.string(),
                "f3" => self.f3 = f.value.string(),
                _ => {}
            }
        }
    }
}

#[derive(Default)]
pub struct ST2Mutation {
    f0: Option<String>,
    f1: Option<String>,
    f2: Option<String>,
    f3: Option<String>,
    preds: Vec<SPred>,
}

impl SMutation for ST2Mutation {
    fn spec(&mut self) -> SSpec {
        let mut s = SSpec { table: "t2", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![SEdge { table: "t3" }] };
        if let Some(v) = self.f0.clone() {
            s.fields.push(SField { column: "f0", value: SValue::Str(v) });
        }
        if let Some(v) = self.f1.clone() {
            s.fields.push(SField { column: "f1", value: SValue::Str(v) });
        }
        if let Some(v) = self.f2.clone() {
            s.fields.push(SField { column: "f2", value: SValue::Str(v) });
        }
        if let Some(v) = self.f3.clone() {
            s.fields.push(SField { column: "f3", value: SValue::Str(v) });
        }
        s
    }
}

pub struct ST2Create<'a> {
    cfg: &'a SConfig,
    m: ST2Mutation,
}

impl<'a> ST2Create<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST2Create { cfg, m: Default::default() }
    }

    pub fn set_f0(mut self, v: String) -> Self {
        self.m.f0 = Some(v);
        self
    }

    pub fn set_f1(mut self, v: String) -> Self {
        self.m.f1 = Some(v);
        self
    }

    pub fn set_f2(mut self, v: String) -> Self {
        self.m.f2 = Some(v);
        self
    }

    pub fn set_f3(mut self, v: String) -> Self {
        self.m.f3 = Some(v);
        self
    }

    pub fn save(mut self) -> ST2 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST2::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST2>().unwrap()
    }
}

pub struct ST2Update<'a> {
    cfg: &'a SConfig,
    m: ST2Mutation,
}

impl<'a> ST2Update<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST2Update { cfg, m: Default::default() }
    }

    pub fn where_(mut self, p: SPred) -> Self {
        self.m.preds.push(p);
        self
    }

    pub fn set_f0(mut self, v: String) -> Self {
        self.m.f0 = Some(v);
        self
    }

    pub fn set_f1(mut self, v: String) -> Self {
        self.m.f1 = Some(v);
        self
    }

    pub fn set_f2(mut self, v: String) -> Self {
        self.m.f2 = Some(v);
        self
    }

    pub fn set_f3(mut self, v: String) -> Self {
        self.m.f3 = Some(v);
        self
    }

    pub fn save(mut self) -> ST2 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST2::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST2>().unwrap()
    }
}

pub struct ST2Query<'a> {
    cfg: &'a SConfig,
    preds: Vec<SPred>,
}

impl<'a> ST2Query<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST2Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: SPred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> ST2 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut SSpec| -> Box<dyn Any> {
            s_execute(&*d, s);
            let mut e = ST2::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = SSpec { table: "t2", query: true, fields: Vec::new(), preds: self.preds, edges: vec![SEdge { table: "t3" }] };
        s.fields.push(SField { column: "f0", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f1", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f2", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f3", value: SValue::Str(String::new()) });
        *s_with_inters(run, &self.cfg.inters).query(&mut s).downcast::<ST2>().unwrap()
    }
}

#[derive(Default)]
pub struct T3 {
    pub f0: i64,
    pub f1: i64,
    pub f2: i64,
    pub f3: i64,
}

impl T3 {
    fn assign(&mut self, fields: &[Field]) {
        for f in fields {
            match f.column {
                "f0" => self.f0 = f.value.int(),
                "f1" => self.f1 = f.value.int(),
                "f2" => self.f2 = f.value.int(),
                "f3" => self.f3 = f.value.int(),
                _ => {}
            }
        }
    }
}

#[derive(Default)]
pub struct T3Mutation {
    f0: Option<i64>,
    f1: Option<i64>,
    f2: Option<i64>,
    f3: Option<i64>,
    preds: Vec<Pred>,
}

impl Mutation for T3Mutation {
    fn spec(&mut self) -> Spec {
        let mut s = Spec { table: "t3", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![Edge { table: "t4" }] };
        if let Some(v) = self.f0.clone() {
            s.fields.push(Field { column: "f0", value: Value::Int(v) });
        }
        if let Some(v) = self.f1.clone() {
            s.fields.push(Field { column: "f1", value: Value::Int(v) });
        }
        if let Some(v) = self.f2.clone() {
            s.fields.push(Field { column: "f2", value: Value::Int(v) });
        }
        if let Some(v) = self.f3.clone() {
            s.fields.push(Field { column: "f3", value: Value::Int(v) });
        }
        s
    }
}

pub struct T3Create<'a> {
    cfg: &'a Config,
    m: T3Mutation,
}

impl<'a> T3Create<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T3Create { cfg, m: Default::default() }
    }

    pub fn set_f0(mut self, v: i64) -> Self {
        self.m.f0 = Some(v);
        self
    }

    pub fn set_f1(mut self, v: i64) -> Self {
        self.m.f1 = Some(v);
        self
    }

    pub fn set_f2(mut self, v: i64) -> Self {
        self.m.f2 = Some(v);
        self
    }

    pub fn set_f3(mut self, v: i64) -> Self {
        self.m.f3 = Some(v);
        self
    }

    pub fn save(mut self) -> T3 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T3::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T3>().unwrap()
    }
}

pub struct T3Update<'a> {
    cfg: &'a Config,
    m: T3Mutation,
}

impl<'a> T3Update<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T3Update { cfg, m: Default::default() }
    }

    pub fn where_(mut self, p: Pred) -> Self {
        self.m.preds.push(p);
        self
    }

    pub fn set_f0(mut self, v: i64) -> Self {
        self.m.f0 = Some(v);
        self
    }

    pub fn set_f1(mut self, v: i64) -> Self {
        self.m.f1 = Some(v);
        self
    }

    pub fn set_f2(mut self, v: i64) -> Self {
        self.m.f2 = Some(v);
        self
    }

    pub fn set_f3(mut self, v: i64) -> Self {
        self.m.f3 = Some(v);
        self
    }

    pub fn save(mut self) -> T3 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T3::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T3>().unwrap()
    }
}

pub struct T3Query<'a> {
    cfg: &'a Config,
    preds: Vec<Pred>,
}

impl<'a> T3Query<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T3Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: Pred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> T3 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut Spec| -> Box<dyn Any> {
            execute(&*d, s);
            let mut e = T3::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = Spec { table: "t3", query: true, fields: Vec::new(), preds: self.preds, edges: vec![Edge { table: "t4" }] };
        s.fields.push(Field { column: "f0", value: Value::Int(0) });
        s.fields.push(Field { column: "f1", value: Value::Int(0) });
        s.fields.push(Field { column: "f2", value: Value::Int(0) });
        s.fields.push(Field { column: "f3", value: Value::Int(0) });
        *with_inters(run, &self.cfg.inters).query(&mut s).downcast::<T3>().unwrap()
    }
}

#[derive(Default)]
pub struct ST3 {
    pub f0: String,
    pub f1: String,
    pub f2: String,
    pub f3: String,
}

impl ST3 {
    fn assign(&mut self, fields: &[SField]) {
        for f in fields {
            match f.column {
                "f0" => self.f0 = f.value.string(),
                "f1" => self.f1 = f.value.string(),
                "f2" => self.f2 = f.value.string(),
                "f3" => self.f3 = f.value.string(),
                _ => {}
            }
        }
    }
}

#[derive(Default)]
pub struct ST3Mutation {
    f0: Option<String>,
    f1: Option<String>,
    f2: Option<String>,
    f3: Option<String>,
    preds: Vec<SPred>,
}

impl SMutation for ST3Mutation {
    fn spec(&mut self) -> SSpec {
        let mut s = SSpec { table: "t3", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![SEdge { table: "t4" }] };
        if let Some(v) = self.f0.clone() {
            s.fields.push(SField { column: "f0", value: SValue::Str(v) });
        }
        if let Some(v) = self.f1.clone() {
            s.fields.push(SField { column: "f1", value: SValue::Str(v) });
        }
        if let Some(v) = self.f2.clone() {
            s.fields.push(SField { column: "f2", value: SValue::Str(v) });
        }
        if let Some(v) = self.f3.clone() {
            s.fields.push(SField { column: "f3", value: SValue::Str(v) });
        }
        s
    }
}

pub struct ST3Create<'a> {
    cfg: &'a SConfig,
    m: ST3Mutation,
}

impl<'a> ST3Create<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST3Create { cfg, m: Default::default() }
    }

    pub fn set_f0(mut self, v: String) -> Self {
        self.m.f0 = Some(v);
        self
    }

    pub fn set_f1(mut self, v: String) -> Self {
        self.m.f1 = Some(v);
        self
    }

    pub fn set_f2(mut self, v: String) -> Self {
        self.m.f2 = Some(v);
        self
    }

    pub fn set_f3(mut self, v: String) -> Self {
        self.m.f3 = Some(v);
        self
    }

    pub fn save(mut self) -> ST3 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST3::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST3>().unwrap()
    }
}

pub struct ST3Update<'a> {
    cfg: &'a SConfig,
    m: ST3Mutation,
}

impl<'a> ST3Update<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST3Update { cfg, m: Default::default() }
    }

    pub fn where_(mut self, p: SPred) -> Self {
        self.m.preds.push(p);
        self
    }

    pub fn set_f0(mut self, v: String) -> Self {
        self.m.f0 = Some(v);
        self
    }

    pub fn set_f1(mut self, v: String) -> Self {
        self.m.f1 = Some(v);
        self
    }

    pub fn set_f2(mut self, v: String) -> Self {
        self.m.f2 = Some(v);
        self
    }

    pub fn set_f3(mut self, v: String) -> Self {
        self.m.f3 = Some(v);
        self
    }

    pub fn save(mut self) -> ST3 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST3::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST3>().unwrap()
    }
}

pub struct ST3Query<'a> {
    cfg: &'a SConfig,
    preds: Vec<SPred>,
}

impl<'a> ST3Query<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST3Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: SPred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> ST3 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut SSpec| -> Box<dyn Any> {
            s_execute(&*d, s);
            let mut e = ST3::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = SSpec { table: "t3", query: true, fields: Vec::new(), preds: self.preds, edges: vec![SEdge { table: "t4" }] };
        s.fields.push(SField { column: "f0", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f1", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f2", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f3", value: SValue::Str(String::new()) });
        *s_with_inters(run, &self.cfg.inters).query(&mut s).downcast::<ST3>().unwrap()
    }
}

#[derive(Default)]
pub struct T4 {
    pub f0: i64,
    pub f1: i64,
    pub f2: i64,
    pub f3: i64,
}

impl T4 {
    fn assign(&mut self, fields: &[Field]) {
        for f in fields {
            match f.column {
                "f0" => self.f0 = f.value.int(),
                "f1" => self.f1 = f.value.int(),
                "f2" => self.f2 = f.value.int(),
                "f3" => self.f3 = f.value.int(),
                _ => {}
            }
        }
    }
}

#[derive(Default)]
pub struct T4Mutation {
    f0: Option<i64>,
    f1: Option<i64>,
    f2: Option<i64>,
    f3: Option<i64>,
    preds: Vec<Pred>,
}

impl Mutation for T4Mutation {
    fn spec(&mut self) -> Spec {
        let mut s = Spec { table: "t4", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![Edge { table: "t5" }] };
        if let Some(v) = self.f0.clone() {
            s.fields.push(Field { column: "f0", value: Value::Int(v) });
        }
        if let Some(v) = self.f1.clone() {
            s.fields.push(Field { column: "f1", value: Value::Int(v) });
        }
        if let Some(v) = self.f2.clone() {
            s.fields.push(Field { column: "f2", value: Value::Int(v) });
        }
        if let Some(v) = self.f3.clone() {
            s.fields.push(Field { column: "f3", value: Value::Int(v) });
        }
        s
    }
}

pub struct T4Create<'a> {
    cfg: &'a Config,
    m: T4Mutation,
}

impl<'a> T4Create<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T4Create { cfg, m: Default::default() }
    }

    pub fn set_f0(mut self, v: i64) -> Self {
        self.m.f0 = Some(v);
        self
    }

    pub fn set_f1(mut self, v: i64) -> Self {
        self.m.f1 = Some(v);
        self
    }

    pub fn set_f2(mut self, v: i64) -> Self {
        self.m.f2 = Some(v);
        self
    }

    pub fn set_f3(mut self, v: i64) -> Self {
        self.m.f3 = Some(v);
        self
    }

    pub fn save(mut self) -> T4 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T4::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T4>().unwrap()
    }
}

pub struct T4Update<'a> {
    cfg: &'a Config,
    m: T4Mutation,
}

impl<'a> T4Update<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T4Update { cfg, m: Default::default() }
    }

    pub fn where_(mut self, p: Pred) -> Self {
        self.m.preds.push(p);
        self
    }

    pub fn set_f0(mut self, v: i64) -> Self {
        self.m.f0 = Some(v);
        self
    }

    pub fn set_f1(mut self, v: i64) -> Self {
        self.m.f1 = Some(v);
        self
    }

    pub fn set_f2(mut self, v: i64) -> Self {
        self.m.f2 = Some(v);
        self
    }

    pub fn set_f3(mut self, v: i64) -> Self {
        self.m.f3 = Some(v);
        self
    }

    pub fn save(mut self) -> T4 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T4::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T4>().unwrap()
    }
}

pub struct T4Query<'a> {
    cfg: &'a Config,
    preds: Vec<Pred>,
}

impl<'a> T4Query<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T4Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: Pred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> T4 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut Spec| -> Box<dyn Any> {
            execute(&*d, s);
            let mut e = T4::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = Spec { table: "t4", query: true, fields: Vec::new(), preds: self.preds, edges: vec![Edge { table: "t5" }] };
        s.fields.push(Field { column: "f0", value: Value::Int(0) });
        s.fields.push(Field { column: "f1", value: Value::Int(0) });
        s.fields.push(Field { column: "f2", value: Value::Int(0) });
        s.fields.push(Field { column: "f3", value: Value::Int(0) });
        *with_inters(run, &self.cfg.inters).query(&mut s).downcast::<T4>().unwrap()
    }
}

#[derive(Default)]
pub struct ST4 {
    pub f0: String,
    pub f1: String,
    pub f2: String,
    pub f3: String,
}

impl ST4 {
    fn assign(&mut self, fields: &[SField]) {
        for f in fields {
            match f.column {
                "f0" => self.f0 = f.value.string(),
                "f1" => self.f1 = f.value.string(),
                "f2" => self.f2 = f.value.string(),
                "f3" => self.f3 = f.value.string(),
                _ => {}
            }
        }
    }
}

#[derive(Default)]
pub struct ST4Mutation {
    f0: Option<String>,
    f1: Option<String>,
    f2: Option<String>,
    f3: Option<String>,
    preds: Vec<SPred>,
}

impl SMutation for ST4Mutation {
    fn spec(&mut self) -> SSpec {
        let mut s = SSpec { table: "t4", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![SEdge { table: "t5" }] };
        if let Some(v) = self.f0.clone() {
            s.fields.push(SField { column: "f0", value: SValue::Str(v) });
        }
        if let Some(v) = self.f1.clone() {
            s.fields.push(SField { column: "f1", value: SValue::Str(v) });
        }
        if let Some(v) = self.f2.clone() {
            s.fields.push(SField { column: "f2", value: SValue::Str(v) });
        }
        if let Some(v) = self.f3.clone() {
            s.fields.push(SField { column: "f3", value: SValue::Str(v) });
        }
        s
    }
}

pub struct ST4Create<'a> {
    cfg: &'a SConfig,
    m: ST4Mutation,
}

impl<'a> ST4Create<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST4Create { cfg, m: Default::default() }
    }

    pub fn set_f0(mut self, v: String) -> Self {
        self.m.f0 = Some(v);
        self
    }

    pub fn set_f1(mut self, v: String) -> Self {
        self.m.f1 = Some(v);
        self
    }

    pub fn set_f2(mut self, v: String) -> Self {
        self.m.f2 = Some(v);
        self
    }

    pub fn set_f3(mut self, v: String) -> Self {
        self.m.f3 = Some(v);
        self
    }

    pub fn save(mut self) -> ST4 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST4::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST4>().unwrap()
    }
}

pub struct ST4Update<'a> {
    cfg: &'a SConfig,
    m: ST4Mutation,
}

impl<'a> ST4Update<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST4Update { cfg, m: Default::default() }
    }

    pub fn where_(mut self, p: SPred) -> Self {
        self.m.preds.push(p);
        self
    }

    pub fn set_f0(mut self, v: String) -> Self {
        self.m.f0 = Some(v);
        self
    }

    pub fn set_f1(mut self, v: String) -> Self {
        self.m.f1 = Some(v);
        self
    }

    pub fn set_f2(mut self, v: String) -> Self {
        self.m.f2 = Some(v);
        self
    }

    pub fn set_f3(mut self, v: String) -> Self {
        self.m.f3 = Some(v);
        self
    }

    pub fn save(mut self) -> ST4 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST4::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST4>().unwrap()
    }
}

pub struct ST4Query<'a> {
    cfg: &'a SConfig,
    preds: Vec<SPred>,
}

impl<'a> ST4Query<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST4Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: SPred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> ST4 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut SSpec| -> Box<dyn Any> {
            s_execute(&*d, s);
            let mut e = ST4::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = SSpec { table: "t4", query: true, fields: Vec::new(), preds: self.preds, edges: vec![SEdge { table: "t5" }] };
        s.fields.push(SField { column: "f0", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f1", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f2", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f3", value: SValue::Str(String::new()) });
        *s_with_inters(run, &self.cfg.inters).query(&mut s).downcast::<ST4>().unwrap()
    }
}
