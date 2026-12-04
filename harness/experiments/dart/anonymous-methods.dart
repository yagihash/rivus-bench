// Uses an anonymous method (`e.{...}`), which is behind the `anonymous-methods` experiment.
// `harness check-experiments` compiles this without the experiment and expects a failure.
void main() {
  final n = 1.{
    return this + 1;
  };
  print(n);
}
