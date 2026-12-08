import 'fakes/fs.dart';
import 'service.dart';
import 'types.dart';

/// Appends one line to the audit file; the request is written by its toString, which the interpolation calls.
void audit(FS fs, Request r, Result res) {
  
  try {
    final line = '$r -> ${res.status}';
    fs.append('audit', line);
    sinkString('k-audit', line);
  } finally {
    closeAudit(fs);
  }
}

void closeAudit(FS fs) {
  
  fs.append('audit', '--');
}
