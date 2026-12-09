// The event bus's data: an event, the subscriber types, and where the subscribers put what they did.

/// One message of the bus: the topic it is for, a number and a text.
class Event {
  final String topic;
  final int n;
  final String text;

  Event(this.topic, this.n, this.text) {
    {{probe}}
  }
}

/// A subscriber takes the events of the topics it subscribed to.
abstract class Subscriber {
  void handle(Event ev);
}

/// A closure that takes an event, as a tear-off of a method with a name.
typedef Fn = void Function(Event ev);

/// What the subscribers are given: the fake writes of the program.
abstract class Out {
  void audit(Event ev);
  void reject(String topic);
  void publish(String line);
  void deadLetter(Event ev);
}
