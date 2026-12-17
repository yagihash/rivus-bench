// The batch pipeline's stages in their order.
import 'stage.dart';
import 'types.dart';

/// The pipeline of the records: trim and mark chained into one stage, then scale when [scaled] is set.
Pipe<Rec> makeStages(String extra, bool scaled) {
  
  return Pipe<Rec>([
    trimStage().then(markStage(extra)),
    if (scaled) scaleStage(),
  ]);
}

/// An element of the list that a marking stage works on.
class Cell {
  String mark = '';
  String rest = '';

  Cell() {
    
  }
}

/// A stage function: it takes the cell [i] out of the list and writes its mark.
List<Cell> markCell(List<Cell> cells, int i, String v) {
  
  final c = cells[i];
  c.mark = v;
  return cells;
}
