// The batch pipeline's stages in their order.
import 'stage.dart';
import 'types.dart';

/// The pipeline of the records: trim and mark chained into one stage, then scale when [scaled] is set.
Pipe<Rec> makeStages(String extra, bool scaled) {
  {{probe}}
  return Pipe<Rec>([
    trimStage().then(markStage(extra)),
    if (scaled) scaleStage(),
  ]);
}
