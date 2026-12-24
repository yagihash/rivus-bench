use super::*;
use std::any::Any;

#[derive(Default)]
pub struct T10 {
    pub f0: i64,
    pub f1: i64,
    pub f2: i64,
    pub f3: i64,
}

impl T10 {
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
pub struct T10Mutation {
    f0: Option<i64>,
    f1: Option<i64>,
    f2: Option<i64>,
    f3: Option<i64>,
    preds: Vec<Pred>,
}

impl Mutation for T10Mutation {
    fn spec(&mut self) -> Spec {
        let mut s = Spec { table: "t10", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![Edge { table: "t11" }] };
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

pub struct T10Create<'a> {
    cfg: &'a Config,
    m: T10Mutation,
}

impl<'a> T10Create<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T10Create { cfg, m: Default::default() }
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

    pub fn save(mut self) -> T10 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T10::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T10>().unwrap()
    }
}

pub struct T10Update<'a> {
    cfg: &'a Config,
    m: T10Mutation,
}

impl<'a> T10Update<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T10Update { cfg, m: Default::default() }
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

    pub fn save(mut self) -> T10 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T10::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T10>().unwrap()
    }
}

pub struct T10Query<'a> {
    cfg: &'a Config,
    preds: Vec<Pred>,
}

impl<'a> T10Query<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T10Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: Pred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> T10 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut Spec| -> Box<dyn Any> {
            execute(&*d, s);
            let mut e = T10::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = Spec { table: "t10", query: true, fields: Vec::new(), preds: self.preds, edges: vec![Edge { table: "t11" }] };
        s.fields.push(Field { column: "f0", value: Value::Int(0) });
        s.fields.push(Field { column: "f1", value: Value::Int(0) });
        s.fields.push(Field { column: "f2", value: Value::Int(0) });
        s.fields.push(Field { column: "f3", value: Value::Int(0) });
        *with_inters(run, &self.cfg.inters).query(&mut s).downcast::<T10>().unwrap()
    }
}

#[derive(Default)]
pub struct ST10 {
    pub f0: String,
    pub f1: String,
    pub f2: String,
    pub f3: String,
}

impl ST10 {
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
pub struct ST10Mutation {
    f0: Option<String>,
    f1: Option<String>,
    f2: Option<String>,
    f3: Option<String>,
    preds: Vec<SPred>,
}

impl SMutation for ST10Mutation {
    fn spec(&mut self) -> SSpec {
        let mut s = SSpec { table: "t10", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![SEdge { table: "t11" }] };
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

pub struct ST10Create<'a> {
    cfg: &'a SConfig,
    m: ST10Mutation,
}

impl<'a> ST10Create<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST10Create { cfg, m: Default::default() }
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

    pub fn save(mut self) -> ST10 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST10::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST10>().unwrap()
    }
}

pub struct ST10Update<'a> {
    cfg: &'a SConfig,
    m: ST10Mutation,
}

impl<'a> ST10Update<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST10Update { cfg, m: Default::default() }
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

    pub fn save(mut self) -> ST10 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST10::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST10>().unwrap()
    }
}

pub struct ST10Query<'a> {
    cfg: &'a SConfig,
    preds: Vec<SPred>,
}

impl<'a> ST10Query<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST10Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: SPred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> ST10 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut SSpec| -> Box<dyn Any> {
            s_execute(&*d, s);
            let mut e = ST10::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = SSpec { table: "t10", query: true, fields: Vec::new(), preds: self.preds, edges: vec![SEdge { table: "t11" }] };
        s.fields.push(SField { column: "f0", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f1", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f2", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f3", value: SValue::Str(String::new()) });
        *s_with_inters(run, &self.cfg.inters).query(&mut s).downcast::<ST10>().unwrap()
    }
}

#[derive(Default)]
pub struct T11 {
    pub f0: i64,
    pub f1: i64,
    pub f2: i64,
    pub f3: i64,
}

impl T11 {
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
pub struct T11Mutation {
    f0: Option<i64>,
    f1: Option<i64>,
    f2: Option<i64>,
    f3: Option<i64>,
    preds: Vec<Pred>,
}

impl Mutation for T11Mutation {
    fn spec(&mut self) -> Spec {
        let mut s = Spec { table: "t11", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![Edge { table: "t0" }] };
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

pub struct T11Create<'a> {
    cfg: &'a Config,
    m: T11Mutation,
}

impl<'a> T11Create<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T11Create { cfg, m: Default::default() }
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

    pub fn save(mut self) -> T11 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T11::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T11>().unwrap()
    }
}

pub struct T11Update<'a> {
    cfg: &'a Config,
    m: T11Mutation,
}

impl<'a> T11Update<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T11Update { cfg, m: Default::default() }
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

    pub fn save(mut self) -> T11 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T11::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T11>().unwrap()
    }
}

pub struct T11Query<'a> {
    cfg: &'a Config,
    preds: Vec<Pred>,
}

impl<'a> T11Query<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T11Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: Pred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> T11 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut Spec| -> Box<dyn Any> {
            execute(&*d, s);
            let mut e = T11::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = Spec { table: "t11", query: true, fields: Vec::new(), preds: self.preds, edges: vec![Edge { table: "t0" }] };
        s.fields.push(Field { column: "f0", value: Value::Int(0) });
        s.fields.push(Field { column: "f1", value: Value::Int(0) });
        s.fields.push(Field { column: "f2", value: Value::Int(0) });
        s.fields.push(Field { column: "f3", value: Value::Int(0) });
        *with_inters(run, &self.cfg.inters).query(&mut s).downcast::<T11>().unwrap()
    }
}

#[derive(Default)]
pub struct ST11 {
    pub f0: String,
    pub f1: String,
    pub f2: String,
    pub f3: String,
}

impl ST11 {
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
pub struct ST11Mutation {
    f0: Option<String>,
    f1: Option<String>,
    f2: Option<String>,
    f3: Option<String>,
    preds: Vec<SPred>,
}

impl SMutation for ST11Mutation {
    fn spec(&mut self) -> SSpec {
        let mut s = SSpec { table: "t11", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![SEdge { table: "t0" }] };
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

pub struct ST11Create<'a> {
    cfg: &'a SConfig,
    m: ST11Mutation,
}

impl<'a> ST11Create<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST11Create { cfg, m: Default::default() }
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

    pub fn save(mut self) -> ST11 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST11::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST11>().unwrap()
    }
}

pub struct ST11Update<'a> {
    cfg: &'a SConfig,
    m: ST11Mutation,
}

impl<'a> ST11Update<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST11Update { cfg, m: Default::default() }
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

    pub fn save(mut self) -> ST11 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST11::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST11>().unwrap()
    }
}

pub struct ST11Query<'a> {
    cfg: &'a SConfig,
    preds: Vec<SPred>,
}

impl<'a> ST11Query<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST11Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: SPred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> ST11 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut SSpec| -> Box<dyn Any> {
            s_execute(&*d, s);
            let mut e = ST11::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = SSpec { table: "t11", query: true, fields: Vec::new(), preds: self.preds, edges: vec![SEdge { table: "t0" }] };
        s.fields.push(SField { column: "f0", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f1", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f2", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f3", value: SValue::Str(String::new()) });
        *s_with_inters(run, &self.cfg.inters).query(&mut s).downcast::<ST11>().unwrap()
    }
}
