// audit: one line is appended to the audit file; the request is written by its Display, and a Drop closes the file.
use crate::fakes_fs::Fs;
use crate::req_types::Request;
use crate::svc_service::Reply;

/// Seal closes the audit file when it goes out of scope.
struct Seal<'a> {
    fs: &'a mut Fs,
}

impl Drop for Seal<'_> {
    fn drop(&mut self) {
        {{probe}}
        self.fs.append("audit", "--");
    }
}

pub fn audit(fs: &mut Fs, r: &Request, res: &Reply) {
    {{probe}}
    let seal = Seal { fs };
    let line = format!("{} -> {}", r, res.status);
    seal.fs.append("audit", &line);
    {{sink "k-audit"}}sink_string_at("k-audit", &line);
}
