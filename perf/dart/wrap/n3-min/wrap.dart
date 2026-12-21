int calls = 0;

typedef Handler = void Function(int);

Handler wrap0(Handler next) {
  return (int r) {
    calls++;
    next(r);
  };
}

Handler drop(Handler next) {
  return (int r) {
    next(0);
  };
}

Handler build0(Handler h) => wrap0(h);

Handler cbuild0(Handler h) => drop(h);

typedef s_Handler = void Function(String);

s_Handler s_wrap0(s_Handler next) {
  return (String r) {
    calls++;
    next(r);
  };
}

s_Handler s_drop(s_Handler next) {
  return (String r) {
    next('');
  };
}

s_Handler s_build0(s_Handler h) => s_wrap0(h);

s_Handler s_cbuild0(s_Handler h) => s_drop(h);
