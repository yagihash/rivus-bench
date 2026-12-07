import 'package:rivus_bench_rt/rt.dart';
import 'fixture.dart';

Future<void> main(List<String> args) =>
    runDriver(args, fixture, extraFiles: ['fixture_part.dart', 'carrier/carrier.dart'], flows: flowVariants);
