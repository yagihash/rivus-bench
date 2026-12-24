use super::*;
use std::any::Any;

#[derive(Default)]
pub struct T5 {
    pub f0: i64,
    pub f1: i64,
    pub f2: i64,
    pub f3: i64,
}

impl T5 {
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
pub struct T5Mutation {
    f0: Option<i64>,
    f1: Option<i64>,
    f2: Option<i64>,
    f3: Option<i64>,
    preds: Vec<Pred>,
}

impl Mutation for T5Mutation {
    fn spec(&mut self) -> Spec {
        let mut s = Spec { table: "t5", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![Edge { table: "t6" }] };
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

pub struct T5Create<'a> {
    cfg: &'a Config,
    m: T5Mutation,
}

impl<'a> T5Create<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T5Create { cfg, m: Default::default() }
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

    pub fn save(mut self) -> T5 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T5::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T5>().unwrap()
    }
}

pub struct T5Update<'a> {
    cfg: &'a Config,
    m: T5Mutation,
}

impl<'a> T5Update<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T5Update { cfg, m: Default::default() }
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

    pub fn save(mut self) -> T5 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T5::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T5>().unwrap()
    }
}

pub struct T5Query<'a> {
    cfg: &'a Config,
    preds: Vec<Pred>,
}

impl<'a> T5Query<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T5Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: Pred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> T5 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut Spec| -> Box<dyn Any> {
            execute(&*d, s);
            let mut e = T5::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = Spec { table: "t5", query: true, fields: Vec::new(), preds: self.preds, edges: vec![Edge { table: "t6" }] };
        s.fields.push(Field { column: "f0", value: Value::Int(0) });
        s.fields.push(Field { column: "f1", value: Value::Int(0) });
        s.fields.push(Field { column: "f2", value: Value::Int(0) });
        s.fields.push(Field { column: "f3", value: Value::Int(0) });
        *with_inters(run, &self.cfg.inters).query(&mut s).downcast::<T5>().unwrap()
    }
}

#[derive(Default)]
pub struct ST5 {
    pub f0: String,
    pub f1: String,
    pub f2: String,
    pub f3: String,
}

impl ST5 {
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
pub struct ST5Mutation {
    f0: Option<String>,
    f1: Option<String>,
    f2: Option<String>,
    f3: Option<String>,
    preds: Vec<SPred>,
}

impl SMutation for ST5Mutation {
    fn spec(&mut self) -> SSpec {
        let mut s = SSpec { table: "t5", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![SEdge { table: "t6" }] };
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

pub struct ST5Create<'a> {
    cfg: &'a SConfig,
    m: ST5Mutation,
}

impl<'a> ST5Create<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST5Create { cfg, m: Default::default() }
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

    pub fn save(mut self) -> ST5 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST5::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST5>().unwrap()
    }
}

pub struct ST5Update<'a> {
    cfg: &'a SConfig,
    m: ST5Mutation,
}

impl<'a> ST5Update<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST5Update { cfg, m: Default::default() }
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

    pub fn save(mut self) -> ST5 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST5::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST5>().unwrap()
    }
}

pub struct ST5Query<'a> {
    cfg: &'a SConfig,
    preds: Vec<SPred>,
}

impl<'a> ST5Query<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST5Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: SPred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> ST5 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut SSpec| -> Box<dyn Any> {
            s_execute(&*d, s);
            let mut e = ST5::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = SSpec { table: "t5", query: true, fields: Vec::new(), preds: self.preds, edges: vec![SEdge { table: "t6" }] };
        s.fields.push(SField { column: "f0", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f1", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f2", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f3", value: SValue::Str(String::new()) });
        *s_with_inters(run, &self.cfg.inters).query(&mut s).downcast::<ST5>().unwrap()
    }
}

#[derive(Default)]
pub struct T6 {
    pub f0: i64,
    pub f1: i64,
    pub f2: i64,
    pub f3: i64,
}

impl T6 {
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
pub struct T6Mutation {
    f0: Option<i64>,
    f1: Option<i64>,
    f2: Option<i64>,
    f3: Option<i64>,
    preds: Vec<Pred>,
}

impl Mutation for T6Mutation {
    fn spec(&mut self) -> Spec {
        let mut s = Spec { table: "t6", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![Edge { table: "t7" }] };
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

pub struct T6Create<'a> {
    cfg: &'a Config,
    m: T6Mutation,
}

impl<'a> T6Create<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T6Create { cfg, m: Default::default() }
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

    pub fn save(mut self) -> T6 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T6::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T6>().unwrap()
    }
}

pub struct T6Update<'a> {
    cfg: &'a Config,
    m: T6Mutation,
}

impl<'a> T6Update<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T6Update { cfg, m: Default::default() }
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

    pub fn save(mut self) -> T6 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T6::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T6>().unwrap()
    }
}

pub struct T6Query<'a> {
    cfg: &'a Config,
    preds: Vec<Pred>,
}

impl<'a> T6Query<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T6Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: Pred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> T6 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut Spec| -> Box<dyn Any> {
            execute(&*d, s);
            let mut e = T6::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = Spec { table: "t6", query: true, fields: Vec::new(), preds: self.preds, edges: vec![Edge { table: "t7" }] };
        s.fields.push(Field { column: "f0", value: Value::Int(0) });
        s.fields.push(Field { column: "f1", value: Value::Int(0) });
        s.fields.push(Field { column: "f2", value: Value::Int(0) });
        s.fields.push(Field { column: "f3", value: Value::Int(0) });
        *with_inters(run, &self.cfg.inters).query(&mut s).downcast::<T6>().unwrap()
    }
}

#[derive(Default)]
pub struct ST6 {
    pub f0: String,
    pub f1: String,
    pub f2: String,
    pub f3: String,
}

impl ST6 {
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
pub struct ST6Mutation {
    f0: Option<String>,
    f1: Option<String>,
    f2: Option<String>,
    f3: Option<String>,
    preds: Vec<SPred>,
}

impl SMutation for ST6Mutation {
    fn spec(&mut self) -> SSpec {
        let mut s = SSpec { table: "t6", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![SEdge { table: "t7" }] };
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

pub struct ST6Create<'a> {
    cfg: &'a SConfig,
    m: ST6Mutation,
}

impl<'a> ST6Create<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST6Create { cfg, m: Default::default() }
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

    pub fn save(mut self) -> ST6 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST6::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST6>().unwrap()
    }
}

pub struct ST6Update<'a> {
    cfg: &'a SConfig,
    m: ST6Mutation,
}

impl<'a> ST6Update<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST6Update { cfg, m: Default::default() }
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

    pub fn save(mut self) -> ST6 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST6::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST6>().unwrap()
    }
}

pub struct ST6Query<'a> {
    cfg: &'a SConfig,
    preds: Vec<SPred>,
}

impl<'a> ST6Query<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST6Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: SPred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> ST6 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut SSpec| -> Box<dyn Any> {
            s_execute(&*d, s);
            let mut e = ST6::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = SSpec { table: "t6", query: true, fields: Vec::new(), preds: self.preds, edges: vec![SEdge { table: "t7" }] };
        s.fields.push(SField { column: "f0", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f1", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f2", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f3", value: SValue::Str(String::new()) });
        *s_with_inters(run, &self.cfg.inters).query(&mut s).downcast::<ST6>().unwrap()
    }
}

#[derive(Default)]
pub struct T7 {
    pub f0: i64,
    pub f1: i64,
    pub f2: i64,
    pub f3: i64,
}

impl T7 {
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
pub struct T7Mutation {
    f0: Option<i64>,
    f1: Option<i64>,
    f2: Option<i64>,
    f3: Option<i64>,
    preds: Vec<Pred>,
}

impl Mutation for T7Mutation {
    fn spec(&mut self) -> Spec {
        let mut s = Spec { table: "t7", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![Edge { table: "t8" }] };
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

pub struct T7Create<'a> {
    cfg: &'a Config,
    m: T7Mutation,
}

impl<'a> T7Create<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T7Create { cfg, m: Default::default() }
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

    pub fn save(mut self) -> T7 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T7::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T7>().unwrap()
    }
}

pub struct T7Update<'a> {
    cfg: &'a Config,
    m: T7Mutation,
}

impl<'a> T7Update<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T7Update { cfg, m: Default::default() }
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

    pub fn save(mut self) -> T7 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T7::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T7>().unwrap()
    }
}

pub struct T7Query<'a> {
    cfg: &'a Config,
    preds: Vec<Pred>,
}

impl<'a> T7Query<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T7Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: Pred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> T7 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut Spec| -> Box<dyn Any> {
            execute(&*d, s);
            let mut e = T7::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = Spec { table: "t7", query: true, fields: Vec::new(), preds: self.preds, edges: vec![Edge { table: "t8" }] };
        s.fields.push(Field { column: "f0", value: Value::Int(0) });
        s.fields.push(Field { column: "f1", value: Value::Int(0) });
        s.fields.push(Field { column: "f2", value: Value::Int(0) });
        s.fields.push(Field { column: "f3", value: Value::Int(0) });
        *with_inters(run, &self.cfg.inters).query(&mut s).downcast::<T7>().unwrap()
    }
}

#[derive(Default)]
pub struct ST7 {
    pub f0: String,
    pub f1: String,
    pub f2: String,
    pub f3: String,
}

impl ST7 {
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
pub struct ST7Mutation {
    f0: Option<String>,
    f1: Option<String>,
    f2: Option<String>,
    f3: Option<String>,
    preds: Vec<SPred>,
}

impl SMutation for ST7Mutation {
    fn spec(&mut self) -> SSpec {
        let mut s = SSpec { table: "t7", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![SEdge { table: "t8" }] };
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

pub struct ST7Create<'a> {
    cfg: &'a SConfig,
    m: ST7Mutation,
}

impl<'a> ST7Create<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST7Create { cfg, m: Default::default() }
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

    pub fn save(mut self) -> ST7 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST7::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST7>().unwrap()
    }
}

pub struct ST7Update<'a> {
    cfg: &'a SConfig,
    m: ST7Mutation,
}

impl<'a> ST7Update<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST7Update { cfg, m: Default::default() }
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

    pub fn save(mut self) -> ST7 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST7::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST7>().unwrap()
    }
}

pub struct ST7Query<'a> {
    cfg: &'a SConfig,
    preds: Vec<SPred>,
}

impl<'a> ST7Query<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST7Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: SPred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> ST7 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut SSpec| -> Box<dyn Any> {
            s_execute(&*d, s);
            let mut e = ST7::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = SSpec { table: "t7", query: true, fields: Vec::new(), preds: self.preds, edges: vec![SEdge { table: "t8" }] };
        s.fields.push(SField { column: "f0", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f1", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f2", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f3", value: SValue::Str(String::new()) });
        *s_with_inters(run, &self.cfg.inters).query(&mut s).downcast::<ST7>().unwrap()
    }
}

#[derive(Default)]
pub struct T8 {
    pub f0: i64,
    pub f1: i64,
    pub f2: i64,
    pub f3: i64,
}

impl T8 {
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
pub struct T8Mutation {
    f0: Option<i64>,
    f1: Option<i64>,
    f2: Option<i64>,
    f3: Option<i64>,
    preds: Vec<Pred>,
}

impl Mutation for T8Mutation {
    fn spec(&mut self) -> Spec {
        let mut s = Spec { table: "t8", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![Edge { table: "t9" }] };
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

pub struct T8Create<'a> {
    cfg: &'a Config,
    m: T8Mutation,
}

impl<'a> T8Create<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T8Create { cfg, m: Default::default() }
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

    pub fn save(mut self) -> T8 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T8::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T8>().unwrap()
    }
}

pub struct T8Update<'a> {
    cfg: &'a Config,
    m: T8Mutation,
}

impl<'a> T8Update<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T8Update { cfg, m: Default::default() }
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

    pub fn save(mut self) -> T8 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T8::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T8>().unwrap()
    }
}

pub struct T8Query<'a> {
    cfg: &'a Config,
    preds: Vec<Pred>,
}

impl<'a> T8Query<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T8Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: Pred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> T8 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut Spec| -> Box<dyn Any> {
            execute(&*d, s);
            let mut e = T8::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = Spec { table: "t8", query: true, fields: Vec::new(), preds: self.preds, edges: vec![Edge { table: "t9" }] };
        s.fields.push(Field { column: "f0", value: Value::Int(0) });
        s.fields.push(Field { column: "f1", value: Value::Int(0) });
        s.fields.push(Field { column: "f2", value: Value::Int(0) });
        s.fields.push(Field { column: "f3", value: Value::Int(0) });
        *with_inters(run, &self.cfg.inters).query(&mut s).downcast::<T8>().unwrap()
    }
}

#[derive(Default)]
pub struct ST8 {
    pub f0: String,
    pub f1: String,
    pub f2: String,
    pub f3: String,
}

impl ST8 {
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
pub struct ST8Mutation {
    f0: Option<String>,
    f1: Option<String>,
    f2: Option<String>,
    f3: Option<String>,
    preds: Vec<SPred>,
}

impl SMutation for ST8Mutation {
    fn spec(&mut self) -> SSpec {
        let mut s = SSpec { table: "t8", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![SEdge { table: "t9" }] };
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

pub struct ST8Create<'a> {
    cfg: &'a SConfig,
    m: ST8Mutation,
}

impl<'a> ST8Create<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST8Create { cfg, m: Default::default() }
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

    pub fn save(mut self) -> ST8 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST8::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST8>().unwrap()
    }
}

pub struct ST8Update<'a> {
    cfg: &'a SConfig,
    m: ST8Mutation,
}

impl<'a> ST8Update<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST8Update { cfg, m: Default::default() }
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

    pub fn save(mut self) -> ST8 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST8::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST8>().unwrap()
    }
}

pub struct ST8Query<'a> {
    cfg: &'a SConfig,
    preds: Vec<SPred>,
}

impl<'a> ST8Query<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST8Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: SPred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> ST8 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut SSpec| -> Box<dyn Any> {
            s_execute(&*d, s);
            let mut e = ST8::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = SSpec { table: "t8", query: true, fields: Vec::new(), preds: self.preds, edges: vec![SEdge { table: "t9" }] };
        s.fields.push(SField { column: "f0", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f1", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f2", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f3", value: SValue::Str(String::new()) });
        *s_with_inters(run, &self.cfg.inters).query(&mut s).downcast::<ST8>().unwrap()
    }
}

#[derive(Default)]
pub struct T9 {
    pub f0: i64,
    pub f1: i64,
    pub f2: i64,
    pub f3: i64,
}

impl T9 {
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
pub struct T9Mutation {
    f0: Option<i64>,
    f1: Option<i64>,
    f2: Option<i64>,
    f3: Option<i64>,
    preds: Vec<Pred>,
}

impl Mutation for T9Mutation {
    fn spec(&mut self) -> Spec {
        let mut s = Spec { table: "t9", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![Edge { table: "t10" }] };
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

pub struct T9Create<'a> {
    cfg: &'a Config,
    m: T9Mutation,
}

impl<'a> T9Create<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T9Create { cfg, m: Default::default() }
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

    pub fn save(mut self) -> T9 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T9::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T9>().unwrap()
    }
}

pub struct T9Update<'a> {
    cfg: &'a Config,
    m: T9Mutation,
}

impl<'a> T9Update<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T9Update { cfg, m: Default::default() }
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

    pub fn save(mut self) -> T9 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn Mutation| -> Box<dyn Any> {
            let mut s = m.spec();
            execute(&*d, &mut s);
            let mut e = T9::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<T9>().unwrap()
    }
}

pub struct T9Query<'a> {
    cfg: &'a Config,
    preds: Vec<Pred>,
}

impl<'a> T9Query<'a> {
    pub fn new(cfg: &'a Config) -> Self {
        T9Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: Pred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> T9 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut Spec| -> Box<dyn Any> {
            execute(&*d, s);
            let mut e = T9::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = Spec { table: "t9", query: true, fields: Vec::new(), preds: self.preds, edges: vec![Edge { table: "t10" }] };
        s.fields.push(Field { column: "f0", value: Value::Int(0) });
        s.fields.push(Field { column: "f1", value: Value::Int(0) });
        s.fields.push(Field { column: "f2", value: Value::Int(0) });
        s.fields.push(Field { column: "f3", value: Value::Int(0) });
        *with_inters(run, &self.cfg.inters).query(&mut s).downcast::<T9>().unwrap()
    }
}

#[derive(Default)]
pub struct ST9 {
    pub f0: String,
    pub f1: String,
    pub f2: String,
    pub f3: String,
}

impl ST9 {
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
pub struct ST9Mutation {
    f0: Option<String>,
    f1: Option<String>,
    f2: Option<String>,
    f3: Option<String>,
    preds: Vec<SPred>,
}

impl SMutation for ST9Mutation {
    fn spec(&mut self) -> SSpec {
        let mut s = SSpec { table: "t9", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![SEdge { table: "t10" }] };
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

pub struct ST9Create<'a> {
    cfg: &'a SConfig,
    m: ST9Mutation,
}

impl<'a> ST9Create<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST9Create { cfg, m: Default::default() }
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

    pub fn save(mut self) -> ST9 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST9::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST9>().unwrap()
    }
}

pub struct ST9Update<'a> {
    cfg: &'a SConfig,
    m: ST9Mutation,
}

impl<'a> ST9Update<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST9Update { cfg, m: Default::default() }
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

    pub fn save(mut self) -> ST9 {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            s_execute(&*d, &mut s);
            let mut e = ST9::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *s_with_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<ST9>().unwrap()
    }
}

pub struct ST9Query<'a> {
    cfg: &'a SConfig,
    preds: Vec<SPred>,
}

impl<'a> ST9Query<'a> {
    pub fn new(cfg: &'a SConfig) -> Self {
        ST9Query { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: SPred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> ST9 {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut SSpec| -> Box<dyn Any> {
            s_execute(&*d, s);
            let mut e = ST9::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = SSpec { table: "t9", query: true, fields: Vec::new(), preds: self.preds, edges: vec![SEdge { table: "t10" }] };
        s.fields.push(SField { column: "f0", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f1", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f2", value: SValue::Str(String::new()) });
        s.fields.push(SField { column: "f3", value: SValue::Str(String::new()) });
        *s_with_inters(run, &self.cfg.inters).query(&mut s).downcast::<ST9>().unwrap()
    }
}
