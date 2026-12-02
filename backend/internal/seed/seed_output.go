package seed

import "Dnyansons/internal/models"

func outputPredictionExtraQuestions() []models.InterviewQuestion {
	return []models.InterviewQuestion{
		{
			Slug:       "output-go-typed-nil-error",
			Category:   models.CategoryOutputPrediction,
			Title:      "Go Typed Nil Pointer Assigned to `error` Interface",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"interfaces", "nil", "go"},
			Summary:    "Predict what `fmt.Println(err == nil)` prints when returning a nil `*MyErr` as `error`.",
			Prompt:     "What will this Go program print?",
			CodeSnippet: `package main
import "fmt"

type MyErr struct{}
func (*MyErr) Error() string { return "boom" }

func check() error {
	var e *MyErr = nil
	return e
}

func main() {
	err := check()
	fmt.Println(err == nil, err != nil)
}`,
			Options: []models.MCQOption{
				{ID: "A", Label: "true false"},
				{ID: "B", Label: "false true"},
				{ID: "C", Label: "Compilation error"},
				{ID: "D", Label: "Runtime panic: nil pointer dereference"},
			},
			CorrectOption: "B",
			Explanation:   "**Correct Answer: B (`false true`)**\n\n`check()` returns an interface holding `(type: *MyErr, value: nil)`. Because its dynamic type is non-nil, `err == nil` is `false`!",
			Hints:         []string{"An interface is nil only when both dynamic type and value are nil."},
		},
		{
			Slug:       "output-go-map-iteration-delete",
			Category:   models.CategoryOutputPrediction,
			Title:      "Go Map Missing Key Zero Value & Comma-Ok Idiom",
			Difficulty: "easy",
			Language:   "go",
			Tags:       []string{"maps", "go"},
			Summary:    "Predict values when reading missing keys and incrementing nil vs initialized maps.",
			Prompt:     "What does this Go snippet output?",
			CodeSnippet: `package main
import "fmt"

func main() {
	m := map[string]int{"a": 0}
	v1, ok1 := m["a"]
	v2, ok2 := m["b"]
	m["b"] += 5
	fmt.Println(v1, ok1, v2, ok2, m["b"])
}`,
			Options: []models.MCQOption{
				{ID: "A", Label: "0 true 0 false 5"},
				{ID: "B", Label: "0 false 0 false 5"},
				{ID: "C", Label: "0 true 0 false 0"},
				{ID: "D", Label: "Runtime panic on m[\"b\"] += 5"},
			},
			CorrectOption: "A",
			Explanation:   "**Correct Answer: A (`0 true 0 false 5`)**\n\n`m[\"a\"]` exists with value `0` (`ok1=true`); `m[\"b\"]` does not (`ok2=false`, zero value `0`); and `m[\"b\"] += 5` reads zero (`0`), adds `5`, and writes `5` into initialized map `m`.",
			Hints:         []string{"Reading a missing key from a non-nil map returns the value's zero value."},
		},
		{
			Slug:       "output-go-slice-subslice-len-cap",
			Category:   models.CategoryOutputPrediction,
			Title:      "Go Sub-Slice Indexing Beyond `len` Within `cap`",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"slices", "internals", "go"},
			Summary:    "Predict `len` and `cap` when reslicing a slice up to its capacity.",
			Prompt:     "What is the output of this Go program?",
			CodeSnippet: `package main
import "fmt"

func main() {
	s := []int{10, 20, 30, 40, 50}
	sub := s[1:3]
	ext := sub[:cap(sub)]
	fmt.Println(len(sub), cap(sub), ext)
}`,
			Options: []models.MCQOption{
				{ID: "A", Label: "2 2 [20 30]"},
				{ID: "B", Label: "2 4 [20 30 40 50]"},
				{ID: "C", Label: "Runtime panic: slice bounds out of range"},
				{ID: "D", Label: "2 5 [20 30 40 50]"},
			},
			CorrectOption: "B",
			Explanation:   "**Correct Answer: B (`2 4 [20 30 40 50]`)**\n\n`sub := s[1:3]` starts at index 1 of a 5-element array, so `len=2, cap=4`. Reslicing `sub[:cap(sub)]` extends length up to capacity (`[20 30 40 50]`).",
			Hints:         []string{"Capacity of `s[i:j]` is `cap(s) - i`."},
		},
		{
			Slug:       "output-go-shadowed-variable-if",
			Category:   models.CategoryOutputPrediction,
			Title:      "Go Short Variable Declaration (`:=`) Shadowing Inside `if`",
			Difficulty: "easy",
			Language:   "go",
			Tags:       []string{"scoping", "shadowing", "go"},
			Summary:    "Predict variable shadowing when `:=` redeclares an outer variable inside an `if` block.",
			Prompt:     "What will be printed?",
			CodeSnippet: `package main
import "fmt"

func main() {
	x := 10
	if true {
		x, y := 20, 30
		fmt.Print(x+y, ":")
	}
	fmt.Println(x)
}`,
			Options: []models.MCQOption{
				{ID: "A", Label: "50:20"},
				{ID: "B", Label: "50:10"},
				{ID: "C", Label: "Compile error: x redeclared"},
				{ID: "D", Label: "30:10"},
			},
			CorrectOption: "B",
			Explanation:   "**Correct Answer: B (`50:10`)**\n\nInside the inner `if` block, `x, y := 20, 30` creates a **new local `x`**, shadowing outer `x`. After the `if` block ends, outer `x` is still `10`.",
			Hints:         []string{"`:=` inside an inner block shadows outer variables of the same name."},
		},
		{
			Slug:       "output-go-recover-in-defer",
			Category:   models.CategoryOutputPrediction,
			Title:      "Go `panic` + `defer` + `recover` Execution Order",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"panic", "recover", "defer"},
			Summary:    "Trace what runs after `panic()` is caught by a deferred `recover()`.",
			Prompt:     "What does this Go program print?",
			CodeSnippet: `package main
import "fmt"

func safe() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Print("recovered:", r, "|")
		}
	}()
	fmt.Print("start|")
	panic("oops")
	fmt.Print("unreachable|")
}

func main() {
	safe()
	fmt.Println("after")
}`,
			Options: []models.MCQOption{
				{ID: "A", Label: "start|recovered:oops|after"},
				{ID: "B", Label: "start|unreachable|recovered:oops|after"},
				{ID: "C", Label: "start|recovered:oops| (then crashes)"},
				{ID: "D", Label: "start|after"},
			},
			CorrectOption: "A",
			Explanation:   "**Correct Answer: A (`start|recovered:oops|after`)**\n\n`panic` unwinds `safe()`, skipping `unreachable|`, runs the deferred `recover()` which catches `\"oops\"`, and execution resumes normally in `main()` after `safe()` returns.",
			Hints:         []string{"Statements after `panic()` in the same function never run; callers continue after `recover()`."},
		},
		{
			Slug:       "output-php-post-increment-expression",
			Category:   models.CategoryOutputPrediction,
			Title:      "PHP Post-Increment vs Pre-Increment & String Increment",
			Difficulty: "medium",
			Language:   "php",
			Tags:       []string{"operators", "types", "php"},
			Summary:    "Predict PHP arithmetic and Perl-style string increment behavior.",
			Prompt:     "What does this PHP snippet output?",
			CodeSnippet: `<?php
$a = 5;
$b = $a++ + ++$a;
$s = 'az';
$s++;
echo "$b|$s";`,
			Options: []models.MCQOption{
				{ID: "A", Label: "12|ba"},
				{ID: "B", Label: "11|ba"},
				{ID: "C", Label: "12|az1"},
				{ID: "D", Label: "10|aa"},
			},
			CorrectOption: "A",
			Explanation:   "**Correct Answer: A (`12|ba`)**\n\n`$a++` yields `5` (then `$a` becomes `6`), `++$a` increments `$a` to `7` and yields `7`, so `$b = 5 + 7 = 12`. PHP's `++` on `'az'` increments alphabetically with carry to `'ba'`!",
			Hints:         []string{"Trace `$a` left-to-right and remember PHP increments `'z'` -> `'a'` with carry."},
		},
		{
			Slug:       "output-php-array-merge-numeric-vs-plus",
			Category:   models.CategoryOutputPrediction,
			Title:      "PHP `array_merge()` vs Array Union (`+`) Operator",
			Difficulty: "medium",
			Language:   "php",
			Tags:       []string{"arrays", "php"},
			Summary:    "Predict how `+` and `array_merge` treat overlapping numeric vs string keys.",
			Prompt:     "What does this PHP snippet print?",
			CodeSnippet: `<?php
$a = [0 => 'a', 'k' => 1];
$b = [0 => 'b', 'k' => 2];
$plus = $a + $b;
$merged = array_merge($a, $b);
echo count($plus) . '|' . $plus['k'] . '|' . count($merged) . '|' . $merged['k'];`,
			Options: []models.MCQOption{
				{ID: "A", Label: "2|1|3|2"},
				{ID: "B", Label: "2|2|2|2"},
				{ID: "C", Label: "3|1|2|2"},
				{ID: "D", Label: "2|1|2|2"},
			},
			CorrectOption: "A",
			Explanation:   "**Correct Answer: A (`2|1|3|2`)**\n\n- `+` keeps the **left** array's keys when keys collide (`$plus` = `[0=>'a', 'k'=>1]`, count 2).\n- `array_merge` **re-indexes numeric keys** (`0 => 'a', 1 => 'b'`) and **overwrites string keys** (`'k' => 2`), yielding count 3!",
			Hints:         []string{"`+` preserves left-side keys; `array_merge` re-indexes integer keys and overwrites string keys."},
		},
		{
			Slug:       "output-php-static-vs-self-inheritance",
			Category:   models.CategoryOutputPrediction,
			Title:      "PHP `self::` vs `static::` Late Static Binding Output",
			Difficulty: "medium",
			Language:   "php",
			Tags:       []string{"oop", "lsb", "php"},
			Summary:    "Predict exact output when calling inherited static methods using `self` vs `static`.",
			Prompt:     "What will this PHP script output?",
			CodeSnippet: `<?php
class Base {
    public static string $tag = 'Base';
    public static function who(): string {
        return self::$tag . ':' . static::$tag;
    }
}
class Child extends Base {
    public static string $tag = 'Child';
}
echo Child::who();`,
			Options: []models.MCQOption{
				{ID: "A", Label: "Child:Child"},
				{ID: "B", Label: "Base:Child"},
				{ID: "C", Label: "Base:Base"},
				{ID: "D", Label: "Child:Base"},
			},
			CorrectOption: "B",
			Explanation:   "**Correct Answer: B (`Base:Child`)**\n\n`self::$tag` resolves lexically to `Base::$tag` (`'Base'`), while `static::$tag` resolves via Late Static Binding to `Child::$tag` (`'Child'`).",
			Hints:         []string{"`self::` binds at definition time; `static::` binds at runtime."},
		},
		{
			Slug:       "output-php-closure-use-value-vs-ref",
			Category:   models.CategoryOutputPrediction,
			Title:      "PHP Closure `use ($x)` vs `use (&$x)` Binding Timing",
			Difficulty: "easy",
			Language:   "php",
			Tags:       []string{"closures", "scope", "php"},
			Summary:    "Predict whether a closure sees mutations made after the closure was created.",
			Prompt:     "What does this PHP code print?",
			CodeSnippet: `<?php
$x = 1;
$byVal = function () use ($x) { return $x; };
$byRef = function () use (&$x) { return $x; };
$x = 10;
echo $byVal() . ':' . $byRef();`,
			Options: []models.MCQOption{
				{ID: "A", Label: "10:10"},
				{ID: "B", Label: "1:10"},
				{ID: "C", Label: "1:1"},
				{ID: "D", Label: "10:1"},
			},
			CorrectOption: "B",
			Explanation:   "**Correct Answer: B (`1:10`)**\n\n`use ($x)` captures `$x` **by value at closure definition time** (`1`), whereas `use (&$x)` binds by reference and reads `$x`'s updated value (`10`).",
			Hints:         []string{"By-value `use` captures at function creation, not invocation."},
		},
		{
			Slug:       "output-sql-left-join-null-where-trap",
			Category:   models.CategoryOutputPrediction,
			Title:      "SQL `LEFT JOIN` With `WHERE` Filter on Right Table",
			Difficulty: "easy",
			Language:   "sql",
			Tags:       []string{"joins", "null", "sql"},
			Summary:    "Predict row count when filtering a `LEFT JOIN` right-table column in `WHERE`.",
			Prompt:     "Given 4 `customers` (ids 1..4) where customers 1, 2, 3 have `'paid'` orders and customer 4 (`DeltaSoft`) has **no** orders, how many rows does this query return?",
			CodeSnippet: `SELECT c.name, o.id
FROM customers c
LEFT JOIN orders o ON o.customer_id = c.id
WHERE o.status = 'paid';`,
			Options: []models.MCQOption{
				{ID: "A", Label: "All 4 customers (DeltaSoft with NULL order id)"},
				{ID: "B", Label: "Only orders belonging to customers 1, 2, 3 (DeltaSoft is excluded)"},
				{ID: "C", Label: "0 rows"},
				{ID: "D", Label: "1 row (DeltaSoft only)"},
			},
			CorrectOption: "B",
			Explanation:   "**Correct Answer: B**\n\nFor `DeltaSoft`, `o.status` is `NULL`, so `WHERE o.status = 'paid'` evaluates to `UNKNOWN` and filters `DeltaSoft` out—turning the `LEFT JOIN` into an `INNER JOIN`. Put `o.status = 'paid'` in `ON` instead!",
			Hints:         []string{"`WHERE` runs after the `LEFT JOIN` creates NULL-padded rows."},
		},
		{
			Slug:       "output-sql-null-arithmetic-coalesce",
			Category:   models.CategoryOutputPrediction,
			Title:      "SQL `NULL` Propagation in Arithmetic & `SUM()` vs `+`",
			Difficulty: "medium",
			Language:   "sql",
			Tags:       []string{"null", "aggregation", "sql"},
			Summary:    "Predict how row-level `a + b` differs from column aggregate `SUM(b)` when `NULL`s are present.",
			Prompt:     "Suppose table `t(a, b)` has 2 rows: `(10, 5)` and `(20, NULL)`. What do `SELECT SUM(a + b), SUM(a) + SUM(b) FROM t;` return?",
			CodeSnippet: `-- Row 1: a=10, b=5
-- Row 2: a=20, b=NULL
SELECT SUM(a + b) AS row_sum, SUM(a) + SUM(b) AS col_sum FROM t;`,
			Options: []models.MCQOption{
				{ID: "A", Label: "row_sum=35, col_sum=35"},
				{ID: "B", Label: "row_sum=15, col_sum=35"},
				{ID: "C", Label: "row_sum=NULL, col_sum=NULL"},
				{ID: "D", Label: "row_sum=15, col_sum=NULL"},
			},
			CorrectOption: "B",
			Explanation:   "**Correct Answer: B (`row_sum=15, col_sum=35`)**\n\n- In Row 2, `20 + NULL` evaluates to `NULL`, and `SUM` ignores `NULL` -> `SUM(a + b) = 15`.\n- `SUM(a) = 30` and `SUM(b) = 5` (ignoring the single `NULL`), so `SUM(a) + SUM(b) = 35`!",
			Hints:         []string{"Row arithmetic `x + NULL` is `NULL`, while `SUM()` skips `NULL` rows."},
		},
		{
			Slug:       "output-sql-group-by-having-order",
			Category:   models.CategoryOutputPrediction,
			Title:      "SQL `WHERE` + `GROUP BY` + `HAVING` Row Survival",
			Difficulty: "easy",
			Language:   "sql",
			Tags:       []string{"group-by", "having", "sql"},
			Summary:    "Trace which groups survive `WHERE status = 'paid'` and `HAVING COUNT(*) >= 2`.",
			Prompt:     "Given `orders(customer_id, status)`: `(1,'paid'), (1,'paid'), (1,'paid'), (2,'paid'), (2,'refunded'), (3,'paid')`, which `customer_id`(s) does this query return?",
			CodeSnippet: `SELECT customer_id
FROM orders
WHERE status = 'paid'
GROUP BY customer_id
HAVING COUNT(*) >= 2;`,
			Options: []models.MCQOption{
				{ID: "A", Label: "1 and 2"},
				{ID: "B", Label: "1 only"},
				{ID: "C", Label: "1, 2, and 3"},
				{ID: "D", Label: "None (0 rows)"},
			},
			CorrectOption: "B",
			Explanation:   "**Correct Answer: B (`1 only`)**\n\n`WHERE status = 'paid'` runs *before* `GROUP BY`, dropping customer 2's `'refunded'` row. Customer 1 has 3 paid orders (`>= 2`), while customers 2 and 3 have only 1 each.",
			Hints:         []string{"Filter out `'refunded'` rows first before counting per customer."},
		},
		{
			Slug:       "output-node-event-loop-order",
			Category:   models.CategoryOutputPrediction,
			Title:      "Node.js `nextTick` vs `Promise` vs `setTimeout` Execution Order",
			Difficulty: "medium",
			Language:   "nodejs",
			Tags:       []string{"event-loop", "promises", "nodejs"},
			Summary:    "Predict exact console log ordering across synchronous code, `nextTick`, Promises, and timers.",
			Prompt:     "What will Node.js print to stdout?",
			CodeSnippet: `console.log('1');
setTimeout(() => console.log('2'), 0);
Promise.resolve().then(() => console.log('3'));
process.nextTick(() => console.log('4'));
console.log('5');`,
			Options: []models.MCQOption{
				{ID: "A", Label: "1 5 4 3 2"},
				{ID: "B", Label: "1 5 3 4 2"},
				{ID: "C", Label: "1 4 3 5 2"},
				{ID: "D", Label: "1 5 2 3 4"},
			},
			CorrectOption: "A",
			Explanation:   "**Correct Answer: A (`1 5 4 3 2`)**\n\nSynchronous calls (`1`, `5`) run first, then `process.nextTick` (`4`), then Promise microtasks (`3`), and finally the `timers` phase (`2`).",
			Hints:         []string{"Sync -> `nextTick` -> Promise microtask -> `setTimeout`."},
		},
		{
			Slug:       "output-node-var-vs-let-loop-timeout",
			Category:   models.CategoryOutputPrediction,
			Title:      "JavaScript `var` vs `let` Inside Async `setTimeout` Loop",
			Difficulty: "easy",
			Language:   "nodejs",
			Tags:       []string{"closures", "scoping", "nodejs"},
			Summary:    "Predict what function-scoped `var` vs block-scoped `let` print after `setTimeout` fires.",
			Prompt:     "What does this Node.js script print?",
			CodeSnippet: `for (var i = 0; i < 3; i++) {
  setTimeout(() => process.stdout.write(i + ''), 10);
}
for (let j = 0; j < 3; j++) {
  setTimeout(() => process.stdout.write(j + ''), 20);
}`,
			Options: []models.MCQOption{
				{ID: "A", Label: "012012"},
				{ID: "B", Label: "333012"},
				{ID: "C", Label: "222012"},
				{ID: "D", Label: "333333"},
			},
			CorrectOption: "B",
			Explanation:   "**Correct Answer: B (`333012`)**\n\n`var i` is function-scoped (single shared binding that ends at `3`), whereas `let j` creates a fresh per-iteration binding (`0`, `1`, `2`).",
			Hints:         []string{"`var` shares one binding across all iterations; `let` binds per iteration."},
		},
		{
			Slug:       "output-node-async-await-microtask-interleave",
			Category:   models.CategoryOutputPrediction,
			Title:      "Node.js `async/await` Suspension & Microtask Interleaving",
			Difficulty: "hard",
			Language:   "nodejs",
			Tags:       []string{"async", "promises", "nodejs"},
			Summary:    "Trace synchronous code inside an `async` function before and after `await`.",
			Prompt:     "What does this script print?",
			CodeSnippet: `async function f() {
  console.log('A');
  await Promise.resolve();
  console.log('B');
}
console.log('C');
f();
Promise.resolve().then(() => console.log('D'));
console.log('E');`,
			Options: []models.MCQOption{
				{ID: "A", Label: "C A E B D"},
				{ID: "B", Label: "C A B E D"},
				{ID: "C", Label: "C E A B D"},
				{ID: "D", Label: "C A E D B"},
			},
			CorrectOption: "A",
			Explanation:   "**Correct Answer: A (`C A E B D`)**\n\nEverything before `await` in `f()` runs **synchronously** (`C`, then `A`). `await Promise.resolve()` suspends `f` and schedules `B` as a microtask **before** `.then(() => console.log('D'))` is queued. Then `E` prints synchronously, followed by microtasks `B` then `D`.",
			Hints:         []string{"Code in an `async` function runs synchronously up to the first `await`."},
		},
		{
			Slug:       "output-node-equality-array-coercion",
			Category:   models.CategoryOutputPrediction,
			Title:      "JavaScript `==` Type Coercion & Object Reference Identity",
			Difficulty: "medium",
			Language:   "nodejs",
			Tags:       []string{"types", "coercion", "nodejs"},
			Summary:    "Predict `[] == ![]` and `[] === []` in JavaScript.",
			Prompt:     "What does `console.log([] == ![], [] == false, [] === [])` output in Node.js?",
			CodeSnippet: `console.log([] == ![], [] == false, [] === []);`,
			Options: []models.MCQOption{
				{ID: "A", Label: "false false false"},
				{ID: "B", Label: "true true false"},
				{ID: "C", Label: "true false false"},
				{ID: "D", Label: "false true false"},
			},
			CorrectOption: "B",
			Explanation:   "**Correct Answer: B (`true true false`)**\n\n1. `![]` is `false` (arrays are truthy). `[] == false` converts `false -> 0` and `[] -> '' -> 0`, yielding `0 == 0` (`true`)!\n2. `[] === []` compares two distinct object references (`false`).",
			Hints:         []string{"`!` converts truthy `[]` to `false`, then `==` coerces both sides to numbers (`0`)."},
		},
		{
			Slug:       "output-react-multiple-setstate-snapshot",
			Category:   models.CategoryOutputPrediction,
			Title:      "React State Snapshot Inside One Click Handler",
			Difficulty: "easy",
			Language:   "react",
			Tags:       []string{"state", "batching", "react"},
			Summary:    "Predict rendered `count` after calling `setCount(count + 1)` vs `setCount(c => c + 1)`.",
			Prompt:     "`count` starts at `0`. User clicks the button **once**. What is rendered on screen?",
			CodeSnippet: `function Counter() {
  const [count, setCount] = useState(0);
  function onClick() {
    setCount(count + 1);
    setCount(count + 1);
    setCount((c) => c + 10);
  }
  return <button onClick={onClick}>{count}</button>;
}`,
			Options: []models.MCQOption{
				{ID: "A", Label: "12"},
				{ID: "B", Label: "11"},
				{ID: "C", Label: "10"},
				{ID: "D", Label: "2"},
			},
			CorrectOption: "B",
			Explanation:   "**Correct Answer: B (`11`)**\n\nIn this render snapshot, `count` is `0`:\n1. `setCount(0 + 1)` queues replace-with-`1`.\n2. `setCount(0 + 1)` queues replace-with-`1`.\n3. `setCount((c) => c + 10)` receives the latest queued value (`1`) and returns `11`!",
			Hints:         []string{"`count` is fixed to `0` throughout the click handler; functional updaters read the queued value."},
		},
		{
			Slug:       "output-react-useeffect-cleanup-order",
			Category:   models.CategoryOutputPrediction,
			Title:      "React `useEffect` Setup & Cleanup Execution Sequence",
			Difficulty: "medium",
			Language:   "react",
			Tags:       []string{"hooks", "useeffect", "react"},
			Summary:    "Trace exact log order when prop `id` changes from `1` to `2`.",
			Prompt:     "Component mounts with `id = 1`, then updates to `id = 2` (in production mode, no StrictMode). What is logged?",
			CodeSnippet: `function Viewer({ id }) {
  console.log('render:' + id);
  useEffect(() => {
    console.log('effect:' + id);
    return () => console.log('cleanup:' + id);
  }, [id]);
  return <span>{id}</span>;
}`,
			Options: []models.MCQOption{
				{ID: "A", Label: "render:1, effect:1, cleanup:1, render:2, effect:2"},
				{ID: "B", Label: "render:1, effect:1, render:2, cleanup:1, effect:2"},
				{ID: "C", Label: "render:1, render:2, effect:1, cleanup:1, effect:2"},
				{ID: "D", Label: "render:1, effect:1, render:2, effect:2, cleanup:1"},
			},
			CorrectOption: "B",
			Explanation:   "**Correct Answer: B (`render:1, effect:1, render:2, cleanup:1, effect:2`)**\n\nOn update, React first runs the render (`render:2`), commits DOM updates, then runs the **previous effect's cleanup** (`cleanup:1`) *before* running the new effect (`effect:2`).",
			Hints:         []string{"React commits the new render before cleaning up the previous effect."},
		},
		{
			Slug:       "output-react-parent-child-effect-order",
			Category:   models.CategoryOutputPrediction,
			Title:      "React Parent vs Child Render & `useEffect` Order",
			Difficulty: "medium",
			Language:   "react",
			Tags:       []string{"hooks", "lifecycle", "react"},
			Summary:    "Predict the order of render logs vs `useEffect` logs between Parent and Child.",
			Prompt:     "What logs on initial mount of `<Parent />` (no StrictMode)?",
			CodeSnippet: `function Child() {
  console.log('Child render');
  useEffect(() => console.log('Child effect'), []);
  return null;
}
function Parent() {
  console.log('Parent render');
  useEffect(() => console.log('Parent effect'), []);
  return <Child />;
}`,
			Options: []models.MCQOption{
				{ID: "A", Label: "Parent render, Parent effect, Child render, Child effect"},
				{ID: "B", Label: "Parent render, Child render, Parent effect, Child effect"},
				{ID: "C", Label: "Parent render, Child render, Child effect, Parent effect"},
				{ID: "D", Label: "Child render, Parent render, Child effect, Parent effect"},
			},
			CorrectOption: "C",
			Explanation:   "**Correct Answer: C (`Parent render, Child render, Child effect, Parent effect`)**\n\nRender runs top-down (`Parent` -> `Child`), while commit/effects fire bottom-up (`Child` finishes mounting before `Parent`'s effect runs)!",
			Hints:         []string{"Renders flow top-down; effects flush bottom-up."},
		},
		{
			Slug:       "output-react-stale-closure-timer",
			Category:   models.CategoryOutputPrediction,
			Title:      "React Stale Closure Inside `setTimeout` + `useEffect`",
			Difficulty: "medium",
			Language:   "react",
			Tags:       []string{"closures", "hooks", "react"},
			Summary:    "Predict what gets logged if `count` updates to `5` before the mount-only timeout fires.",
			Prompt:     "Component mounts with `count = 0`. User clicks +5 immediately (at 100ms). At 1000ms, what does `console.log` print?",
			CodeSnippet: `function Demo() {
  const [count, setCount] = useState(0);
  useEffect(() => {
    const t = setTimeout(() => console.log('Count:', count), 1000);
    return () => clearTimeout(t);
  }, []);
  return <button onClick={() => setCount(5)}>Set 5</button>;
}`,
			Options: []models.MCQOption{
				{ID: "A", Label: "Count: 5"},
				{ID: "B", Label: "Count: 0"},
				{ID: "C", Label: "Count: undefined"},
				{ID: "D", Label: "Nothing (timer is cleared on setCount(5))"},
			},
			CorrectOption: "B",
			Explanation:   "**Correct Answer: B (`Count: 0`)**\n\nBecause deps are `[]`, the effect only ran on mount (does NOT re-run or clear the timer on `setCount(5)`), and its closure captured the mount render's `count = 0`!",
			Hints:         []string{"Empty dependency array `[]` means cleanup only runs on unmount, and closure holds initial `0`."},
		},
	}
}
