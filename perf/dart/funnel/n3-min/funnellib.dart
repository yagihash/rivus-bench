int run(int Function() fn) => exec1(() => fn());

int exec1(int Function() f) => f();

String s_run(String Function() fn) => s_exec1(() => fn());

String s_exec1(String Function() f) => f();
