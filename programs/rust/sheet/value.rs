// value: what a cell shows, which is a number, a text, an error or nothing.

#[derive(Clone, Default)]
pub enum Value {
    #[default]
    Empty,
    Number(i64),
    Text(String),
    Failure(String),
}

impl Value {
    pub fn num(n: i64) -> Value {
        
        Value::Number(n)
    }

    pub fn text(s: &str) -> Value {
        
        Value::Text(s.to_string())
    }

    /// fail makes an error value with its message.
    pub fn fail(message: &str) -> Value {
        
        Value::Failure(message.to_string())
    }

    /// number is the value in arithmetic, where an empty cell counts as zero.
    pub fn number(&self) -> i64 {
        
        match self {
            Value::Number(n) => *n,
            _ => 0,
        }
    }

    /// show is the value as it is shown.
    pub fn show(&self) -> String {
        
        match self {
            Value::Empty => String::new(),
            Value::Number(n) => n.to_string(),
            Value::Text(s) => s.clone(),
            Value::Failure(message) => format!("#{message}"),
        }
    }
}
