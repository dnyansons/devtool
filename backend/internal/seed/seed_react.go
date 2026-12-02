package seed

import "Dnyansons/internal/models"

func reactQuestions() []models.InterviewQuestion {
	return []models.InterviewQuestion{
		{
			Slug:       "react-virtual-dom-fiber-reconciliation",
			Category:   models.CategoryReact,
			Title:      "React Fiber Architecture & Reconciliation Algorithm",
			Difficulty: "medium",
			Language:   "react",
			Tags:       []string{"fiber", "reconciliation", "internals"},
			Summary:    "How React Fiber breaks rendering into interruptible units of work and diffs element trees in O(n).",
			Prompt:     "What problem did the React Fiber rewrite solve compared to the old Stack Reconciler, and what are React's two heuristics for O(n) tree diffing?",
			CodeSnippet: `// Different element type tears down old subtree; same type updates props in-place
isEdit ? <Editor key="ed" /> : <Preview key="pv" />`,
			Explanation: "The legacy Stack Reconciler walked the component tree synchronously and could not pause mid-render, dropping frames on complex UIs.\n" +
				"- **React Fiber** models each UI node as a linked-list Fiber unit of work with priority lanes, enabling **interruptible, time-sliced rendering** (render phase can pause/abort; commit phase mutates the DOM synchronously).\n" +
				"- **O(n) Diffing Heuristics:** (1) Elements of different types produce completely different trees (teardown + remount), and (2) stable `key` props identify moved children across re-renders.",
			Hints: []string{"Distinguish interruptible render phase from synchronous commit phase."},
		},
		{
			Slug:       "react-keys-reconciliation-index-pitfall",
			Category:   models.CategoryReact,
			Title:      "Why Array Index Keys (`key={idx}`) Break Stateful Lists",
			Difficulty: "easy",
			Language:   "react",
			Tags:       []string{"keys", "lists", "reconciliation"},
			Summary:    "Predict what happens to controlled/uncontrolled input state when prepending or deleting items keyed by index.",
			Prompt:     "Why is `key={index}` harmful when list items can be reordered, inserted at the top, or deleted? When is index-as-key acceptable?",
			CodeSnippet: `{items.map((item) => (
  <Row key={item.id} item={item} /> // stable unique ID, not array index!
))}`,
			Explanation: "When you prepend an item to an index-keyed list, the old item 0 becomes index 1, so React matches `key=0` to the new item and reuses the old component instance's local DOM/hook state (like checkbox ticks or `<input>` text) on the wrong row!\n" +
				"- Always use a **stable, unique ID** (`item.id`). Index keys are only safe for static, append-only lists whose items have no local state or reordering.",
			Hints: []string{"Trace which Fiber node React matches when a new item shifts indices 0 -> 1."},
		},
		{
			Slug:       "react-useeffect-vs-uselayouteffect",
			Category:   models.CategoryReact,
			Title:      "`useEffect` vs `useLayoutEffect` Timing & Paint Flicker",
			Difficulty: "medium",
			Language:   "react",
			Tags:       []string{"hooks", "lifecycle", "dom"},
			Summary:    "Exact browser commit/paint timing differences between asynchronous `useEffect` and synchronous `useLayoutEffect`.",
			Prompt:     "When should you choose `useLayoutEffect` over `useEffect`, and what warning occurs if you use `useLayoutEffect` during SSR?",
			CodeSnippet: `useLayoutEffect(() => {
  const rect = ref.current.getBoundingClientRect();
  setPos({ top: rect.bottom }); // runs BEFORE browser paints!
}, []);`,
			Explanation: "- **`useEffect`**: Runs **asynchronously after** React commits DOM updates and the browser paints the screen—ideal for network fetches, subscriptions, and analytics without blocking visual frames.\n" +
				"- **`useLayoutEffect`**: Runs **synchronously after DOM mutation, before browser paint**—needed when measuring layout (`getBoundingClientRect`) and immediately repositioning tooltips/scrolls so users never see a 1-frame flicker.\n" +
				"- During **SSR**, `useLayoutEffect` logs a warning because there is no DOM/paint on the server.",
			Hints: []string{"Think about DOM measurement before browser paint vs visual flicker."},
		},
		{
			Slug:       "react-stale-closures-in-hooks",
			Category:   models.CategoryReact,
			Title:      "Stale Closures in `useEffect`, Timers & Event Listeners",
			Difficulty: "medium",
			Language:   "react",
			Tags:       []string{"hooks", "closures", "bugs"},
			Summary:    "Why `setInterval` inside `useEffect(..., [])` sees `count === 0` forever and three clean fixes.",
			Prompt:     "In the snippet below, why does `count` stay stuck at `1` (or log `0` repeatedly)? Give two idiomatic React fixes.",
			CodeSnippet: `useEffect(() => {
  const id = setInterval(() => {
    setCount(count + 1); // stale closure captures initial count = 0!
  }, 1000);
  return () => clearInterval(id);
}, []);`,
			Explanation: "Because the `useEffect` dependency array is `[]`, the effect callback only runs on mount and closes over the first render's `count` (`0`) forever.\n\n" +
				"**Fixes:**\n" +
				"1. **Functional state updater**: `setCount((c) => c + 1)` removes the dependency on `count` cleanly.\n" +
				"2. **`useRef` mirror** (when an interval/listener needs to read the latest non-setter value without resetting the timer): update `latestRef.current = value` on render.",
			Hints: []string{"Functional updater `setCount(c => c + 1)` or `useRef`."},
		},
		{
			Slug:       "react-state-batching-functional-updates",
			Category:   models.CategoryReact,
			Title:      "React 18 Automatic Batching & Functional State Updaters",
			Difficulty: "easy",
			Language:   "react",
			Tags:       []string{"react18", "state", "rendering"},
			Summary:    "How React 18 batches updates inside Promises/setTimeout and when `flushSync` is needed.",
			Prompt:     "How did state batching change in React 18 compared to React 17, and what happens if you call `setCount(count + 1)` three times in one click handler?",
			CodeSnippet: `fetch('/api/save').then(() => {
  setSaved(true);
  setLoading(false); // React 18 batches both into ONE re-render!
});`,
			Explanation: "- In **React 17**, only React synthetic event handlers batched updates; updates inside `setTimeout` or `fetch().then(...)` triggered separate renders per `setState`.\n" +
				"- In **React 18 (`createRoot`)**, **automatic batching** groups all state updates across Promises, timeouts, and native listeners into a single re-render (opt out only via `ReactDOM.flushSync` when immediate DOM measurement is required).\n" +
				"- Calling `setCount(count + 1)` three times in the same render snapshot only increments by `1`; use `setCount((c) => c + 1)` to queue sequential updates.",
			Hints: []string{"Compare React 17 Promise callbacks vs React 18 `createRoot` batching."},
		},
		{
			Slug:       "react-usememo-usecallback-react-memo",
			Category:   models.CategoryReact,
			Title:      "`React.memo`, `useMemo` & `useCallback`: When They Help vs Hurt",
			Difficulty: "medium",
			Language:   "react",
			Tags:       []string{"performance", "memoization", "hooks"},
			Summary:    "Understand referential equality and why memoizing cheap components or passing inline objects breaks `React.memo`.",
			Prompt:     "Why does wrapping `<Child onSave={handleSave} />` in `React.memo` still re-render `<Child>` on every parent render if `handleSave` is not wrapped in `useCallback` (or if `style={{ color: 'red' }}` is passed inline)?",
			CodeSnippet: `const onSave = useCallback((id) => saveItem(id), []);
return <MemoizedRow onSave={onSave} />;`,
			Explanation: "- **`React.memo`** performs a shallow `Object.is` comparison on props. A newly created inline function `() => ...` or object `{}` has a new reference every render, defeating `React.memo`.\n" +
				"- **`useCallback(fn, deps)`** stabilizes the function reference across renders; **`useMemo(calc, deps)`** caches expensive derived values or object references.\n" +
				"- **Don't overuse**: Memoization adds memory + dependency-array comparison overhead; measure with React DevTools Profiler first, and prefer **state colocation** or passing `children` props!",
			Hints: []string{"Think about `Object.is` shallow prop comparison and referential identity."},
		},
		{
			Slug:       "react-context-performance-pitfalls",
			Category:   models.CategoryReact,
			Title:      "Context API Re-Render Pitfalls & Splitting Contexts",
			Difficulty: "medium",
			Language:   "react",
			Tags:       []string{"context", "state-management", "performance"},
			Summary:    "Why putting `{ user, theme, setTheme }` in one Context re-renders every consumer and how to prevent it.",
			Prompt:     "Why does `<AppContext.Provider value={{ state, dispatch }}>` cause every consumer in the tree to re-render when `App` renders, and how do you optimize Context?",
			CodeSnippet: `const value = useMemo(() => ({ user }), [user]);
// Even better: split StateContext and DispatchContext!`,
			Explanation: "1. Passing an un-memoized inline object `value={{ state, setState }}` creates a new object reference on every parent render, forcing **all** `useContext` consumers to re-render.\n" +
				"2. Even when memoized, updating one field in a giant monolithic context re-renders consumers that only read unrelated fields (or only need `dispatch`).\n" +
				"**Fixes:** Memoize `value`, **split read-state and stable dispatch** into separate contexts, split by domain (`AuthContext` vs `ThemeContext`), or adopt Zustand/Redux selectors for high-frequency state.",
			Hints: []string{"Consider splitting State vs Dispatch contexts and memoizing `value`."},
		},
		{
			Slug:       "react-useref-vs-usestate",
			Category:   models.CategoryReact,
			Title:      "`useRef` vs `useState` & `forwardRef` / `useImperativeHandle`",
			Difficulty: "easy",
			Language:   "react",
			Tags:       []string{"hooks", "refs", "dom"},
			Summary:    "Mutable persistence across renders without triggering re-renders, plus exposing imperative child APIs.",
			Prompt:     "How does mutating `ref.current` differ from calling `setState`? Why shouldn't you read or write `ref.current` during the render body (except lazy init)?",
			CodeSnippet: `const timerRef = useRef(null);
// Mutable container persisted across renders; updating .current does NOT trigger re-render.`,
			Explanation: "- **`useState`** triggers a component re-render on updates and returns an immutable snapshot per render.\n" +
				"- **`useRef`** returns a stable `{ current }` box whose mutations do **not** trigger re-renders—ideal for DOM nodes, timer IDs, WebSocket handles, and previous values.\n" +
				"- Reading/writing `ref.current` during render breaks **render purity** (and tears under React 18 concurrent rendering); perform ref mutations inside event handlers or `useEffect`.",
			Hints: []string{"Think about render purity and triggering vs skipping re-renders."},
		},
		{
			Slug:       "react-controlled-vs-uncontrolled-components",
			Category:   models.CategoryReact,
			Title:      "Controlled vs Uncontrolled Form Inputs & `defaultValue`",
			Difficulty: "easy",
			Language:   "react",
			Tags:       []string{"forms", "inputs", "patterns"},
			Summary:    "Compare React-state-driven inputs against DOM-ref/FormData inputs and React's controlled-to-uncontrolled warning.",
			Prompt:     "What causes the warning `A component is changing an uncontrolled input to be controlled`, and when are uncontrolled forms (`FormData` + `defaultValue`) preferable?",
			CodeSnippet: `<input value={name ?? ''} onChange={(e) => setName(e.target.value)} />`,
			Explanation: "- The warning fires when `value` starts as `undefined` (uncontrolled) and later becomes a string (controlled)—always initialize state to `''` or use `name ?? ''`.\n" +
				"- **Controlled** (`value` + `onChange`): Best for live validation, character masks, conditional field disabling, and instant search.\n" +
				"- **Uncontrolled** (`defaultValue` + `new FormData(e.currentTarget)` / React Hook Form): Avoids re-rendering large forms on every keystroke and handles `<input type=\"file\">` (which is always uncontrolled).",
			Hints: []string{"Look at `undefined` vs `''` initial `value` prop."},
		},
		{
			Slug:       "react-useeffect-cleanup-race-conditions",
			Category:   models.CategoryReact,
			Title:      "Preventing Async Race Conditions in `useEffect` Data Fetching",
			Difficulty: "medium",
			Language:   "react",
			Tags:       []string{"hooks", "async", "abortcontroller"},
			Summary:    "Avoid stale out-of-order HTTP responses overwriting newer state when search queries change rapidly.",
			Prompt:     "User types `\"a\"` then `\"ab\"`. Request 1 (`\"a\"`) resolves *after* Request 2 (`\"ab\"`) and overwrites the UI with stale results! How do you fix this in `useEffect`?",
			CodeSnippet: `useEffect(() => {
  const ctrl = new AbortController();
  fetch('/api/search?q=' + q, { signal: ctrl.signal })
    .then((r) => r.json())
    .then(setResults)
    .catch((e) => { if (e.name !== 'AbortError') setErr(e); });
  return () => ctrl.abort();
}, [q]);`,
			Explanation: "Return a cleanup function from `useEffect` that either:\n" +
				"1. Calls **`ctrl.abort()`** via `AbortController` (canceling in-flight `fetch` and preventing stale state updates), AND/OR\n" +
				"2. Tracks an `let ignore = false; return () => { ignore = true; };` boolean flag before calling `setState`.\n" +
				"In production apps, libraries like TanStack Query handle deduplication, caching, and cancellation automatically.",
			Hints: []string{"Use `AbortController` or a closure `ignore` flag in the cleanup function."},
		},
		{
			Slug:       "react-strictmode-double-invocation",
			Category:   models.CategoryReact,
			Title:      "Why `React.StrictMode` Runs Effects & Renders Twice in Dev",
			Difficulty: "easy",
			Language:   "react",
			Tags:       []string{"strictmode", "hooks", "debugging"},
			Summary:    "Understand React 18's mount -> unmount -> remount stress test in development mode.",
			Prompt:     "Why does `React.StrictMode` invoke component functions and `useEffect` setup/cleanup twice in development (and NOT in production)? What bugs is it designed to catch?",
			CodeSnippet: `<React.StrictMode>
  <App />
</React.StrictMode>`,
			Explanation: "In development only, React 18 `StrictMode`:\n" +
				"1. Calls render bodies, `useState` initializers, and `useMemo` twice to catch **impure renders**.\n" +
				"2. Simulates **mount -> cleanup -> remount** on `useEffect` to expose **missing cleanup functions** (leaked WebSockets, duplicate event listeners, un-aborted fetches) and prepare apps for React's future Offscreen/Activity state preservation.",
			Hints: []string{"Think about missing `useEffect` cleanup functions and render purity."},
		},
		{
			Slug:       "react-custom-hooks-design",
			Category:   models.CategoryReact,
			Title:      "Rules of Hooks & Designing Reusable Custom Hooks",
			Difficulty: "easy",
			Language:   "react",
			Tags:       []string{"hooks", "patterns", "architecture"},
			Summary:    "Why hooks cannot be called conditionally and how custom hooks share stateful logic without sharing state.",
			Prompt:     "Why must Hooks always be called at the top level in the exact same order? If two components call `useDebounce()`, do they share the same state?",
			CodeSnippet: `function useDebounce(value, delay = 250) {
  const [debounced, setDebounced] = useState(value);
  useEffect(() => {
    const t = setTimeout(() => setDebounced(value), delay);
    return () => clearTimeout(t);
  }, [value, delay]);
  return debounced;
}`,
			Explanation: "- React stores each component instance's hook states in a **linked list on its Fiber node**, matched strictly by **call order** across renders. Calling a hook inside an `if` or loop shifts subsequent hook indices and corrupts state.\n" +
				"- Calling a custom hook in two components shares **logic**, NOT state—each call allocates independent hook slots on that component's Fiber.",
			Hints: []string{"Remember Fiber stores hooks as an ordered linked list per component instance."},
		},
		{
			Slug:       "react-concurrent-usetransition-usedeferredvalue",
			Category:   models.CategoryReact,
			Title:      "React 18 Concurrent UI: `useTransition` vs `useDeferredValue`",
			Difficulty: "hard",
			Language:   "react",
			Tags:       []string{"react18", "concurrent", "performance"},
			Summary:    "Keep typing/clicking urgent while marking heavy list filtering or tab renders as interruptible transitions.",
			Prompt:     "Contrast `startTransition` (`useTransition`) and `useDeferredValue` when filtering a 20,000-row table as a user types.",
			CodeSnippet: `const [isPending, startTransition] = useTransition();
const onChange = (e) => {
  setQuery(e.target.value); // urgent input update
  startTransition(() => setFilterText(e.target.value)); // interruptible!
};`,
			Explanation: "- **`useTransition`**: Wraps the **state setter** you own (`startTransition(() => setTab(next))`) as a low-priority interruptible transition and gives an `isPending` boolean.\n" +
				"- **`useDeferredValue(value)`**: Defers a **prop or derived value** when you don't control the setter (e.g., passed from a parent); React keeps the input responsive and interrupts stale heavy renders whenever new keystrokes arrive.",
			Hints: []string{"Compare wrapping a state setter (`useTransition`) vs deferring a received prop (`useDeferredValue`)."},
		},
		{
			Slug:       "react-usereducer-vs-usestate",
			Category:   models.CategoryReact,
			Title:      "`useReducer` vs `useState` for Complex State Transitions",
			Difficulty: "easy",
			Language:   "react",
			Tags:       []string{"hooks", "state", "patterns"},
			Summary:    "Centralize interconnected state transitions, guarantee stable `dispatch`, and prevent impossible states.",
			Prompt:     "When should you refactor multiple `useState` hooks (`loading`, `data`, `error`) into a single `useReducer`? What stability guarantee does `dispatch` offer?",
			CodeSnippet: `const [state, dispatch] = useReducer(reducer, { status: 'idle', data: null, error: null });`,
			Explanation: "- Use **`useReducer`** when multiple fields change together in response to one event (eliminating impossible states like `loading: true` + `error: '404'` simultaneously), when next state depends on complex prior state, or to extract pure testable transition logic.\n" +
				"- React guarantees **`dispatch` has a stable identity** across renders, so passing `dispatch` down through Context or memoized children never causes unnecessary re-renders.",
			Hints: []string{"Think about eliminating impossible boolean flag combinations and stable `dispatch` identity."},
		},
		{
			Slug:       "react-error-boundaries-and-suspense",
			Category:   models.CategoryReact,
			Title:      "Error Boundaries (`componentDidCatch`) vs `try/catch` & `Suspense`",
			Difficulty: "medium",
			Language:   "react",
			Tags:       []string{"error-handling", "suspense", "architecture"},
			Summary:    "What errors Error Boundaries catch (and miss), why they remain class components, and pairing with `React.lazy`.",
			Prompt:     "Why doesn't a React Error Boundary catch errors thrown inside an `onClick` handler or `setTimeout`? How do you handle both render errors and event-handler errors?",
			CodeSnippet: `class ErrorBoundary extends React.Component {
  state = { hasError: false };
  static getDerivedStateFromError() { return { hasError: true }; }
  componentDidCatch(err, info) { logError(err, info); }
  render() { return this.state.hasError ? this.props.fallback : this.props.children; }
}`,
			Explanation: "- **Error Boundaries** catch errors thrown during **rendering, lifecycle methods, and constructors** of descendant components.\n" +
				"- They do **not** catch errors inside **event handlers**, **`setTimeout`/async Promises**, or **SSR**, because those happen outside React's render stack—use `try/catch` inside handlers (or rethrow into state / `react-error-boundary`'s `useErrorBoundary()`).\n" +
				"- Pair `<Suspense fallback={<Spinner />}>` with `React.lazy(() => import('./Chart'))` for route/component code splitting.",
			Hints: []string{"Distinguish render-phase exceptions from async/event-handler exceptions."},
		},
		{
			Slug:       "react-portals-event-bubbling",
			Category:   models.CategoryReact,
			Title:      "React Portals (`createPortal`) & Synthetic Event Bubbling",
			Difficulty: "medium",
			Language:   "react",
			Tags:       []string{"portals", "modals", "events"},
			Summary:    "Render modals/tooltips into `document.body` while preserving React Context and event bubbling.",
			Prompt:     "If a `<Modal>` uses `createPortal(children, document.body)` from inside a `<div onClick={handleParentClick}>`, does clicking inside `<Modal>` still trigger `handleParentClick`?",
			CodeSnippet: `return ReactDOM.createPortal(<div className="modal">{children}</div>, document.body);`,
			Explanation: "**Yes!** Even though the portal DOM node mounts directly under `document.body` (escaping parent `overflow: hidden` and `z-index` stacking contexts), React's **event bubbling follows the React component tree (Fiber tree)**, NOT the physical DOM tree!\n" +
				"- Portals also continue receiving React **Context** from their logical ancestor tree. Call `e.stopPropagation()` inside the modal if parent click handlers shouldn't fire.",
			Hints: []string{"Separate physical DOM hierarchy from logical React Fiber tree bubbling."},
		},
		{
			Slug:       "react-composition-children-vs-prop-drilling",
			Category:   models.CategoryReact,
			Title:      "Component Composition (`children` Prop) to Avoid Re-Renders & Prop Drilling",
			Difficulty: "easy",
			Language:   "react",
			Tags:       []string{"composition", "performance", "patterns"},
			Summary:    "How lifting JSX into `children` prevents expensive subtrees from re-rendering when wrapper state changes.",
			Prompt:     "Suppose `<ScrollWrapper>` tracks `scrollY` in state and wraps `<ExpensiveChart />`. Why does passing `<ExpensiveChart />` as `children` keep it from re-rendering on scroll without `React.memo`?",
			CodeSnippet: `function ScrollWrapper({ children }) {
  const [y, setY] = useState(0);
  return <div onScroll={(e) => setY(e.target.scrollTop)}>{children}</div>;
}
// Parent creates children element once; ScrollWrapper re-renders with identical children reference!`,
			Explanation: "When `<App>` renders `<ScrollWrapper><ExpensiveChart /></ScrollWrapper>`, the React element object for `<ExpensiveChart />` is created by `<App>`.\n" +
				"- When `ScrollWrapper` calls `setY`, `ScrollWrapper` re-renders, but its **`props.children` reference is unchanged** (`Object.is(prevChildren, nextChildren) === true`)—so React automatically **bails out** of re-rendering `<ExpensiveChart />`!",
			Hints: []string{"Trace which component creates the JSX element object for `children`."},
		},
		{
			Slug:       "react-ssr-hydration-mismatches",
			Category:   models.CategoryReact,
			Title:      "SSR, Hydration & Fixing Hydration Mismatch Errors",
			Difficulty: "hard",
			Language:   "react",
			Tags:       []string{"ssr", "hydration", "nextjs"},
			Summary:    "Why `Date.now()`, `window`, or `localStorage` inside render cause hydration mismatches and how `useEffect` / `useId` solve them.",
			Prompt:     "What happens during React hydration on the client, and why does rendering `new Date().toLocaleTimeString()` or `typeof window !== 'undefined'` directly in JSX trigger a hydration mismatch?",
			CodeSnippet: `const id = useId(); // deterministic across SSR & client hydration!
const [mounted, setMounted] = useState(false);
useEffect(() => setMounted(true), []);`,
			Explanation: "During **hydration**, `hydrateRoot` attaches event listeners to server-rendered HTML and expects the **first client render** to produce the **exact same DOM tree** as the server.\n" +
				"- Reading `window`, `localStorage`, `Math.random()`, or current time during render produces different markup between server and client.\n" +
				"- **Fixes:** Use React 18 **`useId()`** for deterministic accessibility IDs, and defer browser-only state (`localStorage`, viewport) into **`useEffect`** (after hydration).",
			Hints: []string{"First client render must match server HTML byte-for-byte."},
		},
		{
			Slug:       "react-server-components-vs-client-components",
			Category:   models.CategoryReact,
			Title:      "React Server Components (RSC) vs Client Components",
			Difficulty: "hard",
			Language:   "react",
			Tags:       []string{"rsc", "architecture", "react18+"},
			Summary:    "Zero-bundle server rendering with direct DB access vs interactive browser islands (`'use client'`).",
			Prompt:     "How do React Server Components (RSC) differ from traditional SSR, and why can't a Server Component call `useState` or `useEffect`?",
			CodeSnippet: `// Server Component (0 KB sent to client JS bundle):
export default async function ProfilePage({ id }) {
  const user = await db.query('SELECT * FROM users WHERE id = ?', [id]);
  return <ClientEditForm initialUser={user} />;
}`,
			Explanation: "- **Traditional SSR** still ships the entire component JS bundle to the browser so it can hydrate and run hooks.\n" +
				"- **React Server Components (RSC)** execute **exclusively on the server** (can `await` DBs/files directly), stream serialized UI payload to the client, and ship **zero JS bundle bytes** for server-only dependencies.\n" +
				"- Because RSCs never run in the browser, they cannot use interactive hooks (`useState`, `useEffect`) or browser APIs—mark interactive leaf boundaries with `'use client'`.",
			Hints: []string{"Contrast SSR hydration bundles vs zero-bundle server-only execution."},
		},
		{
			Slug:       "react-usesyncexternalstore",
			Category:   models.CategoryReact,
			Title:      "Subscribing to External Stores Safely with `useSyncExternalStore`",
			Difficulty: "hard",
			Language:   "react",
			Tags:       []string{"react18", "hooks", "concurrent"},
			Summary:    "Prevent UI tearing in Concurrent React when reading browser APIs or non-React state stores.",
			Prompt:     "What is 'tearing' in Concurrent React, and how does `useSyncExternalStore(subscribe, getSnapshot, getServerSnapshot)` prevent it?",
			CodeSnippet: `const width = useSyncExternalStore(
  (cb) => { window.addEventListener('resize', cb); return () => window.removeEventListener('resize', cb); },
  () => window.innerWidth,
  () => 1280 // SSR snapshot!
);`,
			Explanation: "**Tearing** occurs when a concurrent render pauses and an external store (Redux/Zustand/`window.innerWidth`) mutates mid-render—causing two components in the same commit to display inconsistent versions of the same state.\n" +
				"- **`useSyncExternalStore`** forces consistent synchronous snapshots across a render pass and supports a dedicated `getServerSnapshot` for SSR hydration.",
			Hints: []string{"Think about consistent snapshots across an interruptible concurrent render."},
		},
		{
			Slug:       "react-synthetic-events-and-delegation",
			Category:   models.CategoryReact,
			Title:      "React Synthetic Events & Root Event Delegation",
			Difficulty: "easy",
			Language:   "react",
			Tags:       []string{"events", "internals", "react17+"},
			Summary:    "How React attaches a single delegated listener at the root container and what changed in React 17+.",
			Prompt:     "Where does React attach DOM event listeners (`onClick`), and what changed about `SyntheticEvent` pooling and attachment target in React 17+?",
			CodeSnippet: `// React 17+: listeners attach to the root container (<div id="root">), NOT document!
// Event pooling was removed: reading e.target inside async callbacks works without e.persist().`,
			Explanation: "- React uses **event delegation**: instead of binding `onclick` on every DOM node, it binds delegated handlers at the **root container** (`#root` since React 17; previously `document` in React 16, which broke micro-frontends and `stopPropagation`).\n" +
				"- React 17 also **removed `SyntheticEvent` pooling**, so accessing `e.target` inside `setTimeout` or state updaters no longer requires `e.persist()`.",
			Hints: []string{"Mention `#root` vs `document` attachment and removal of event pooling."},
		},
		{
			Slug:       "react-state-colocation-and-lifting",
			Category:   models.CategoryReact,
			Title:      "Lifting State Up vs State Colocation",
			Difficulty: "easy",
			Language:   "react",
			Tags:       []string{"architecture", "state", "performance"},
			Summary:    "Keep state as close as possible to where it is used, lifting only when siblings must synchronize.",
			Prompt:     "Why can indiscriminately putting all UI state (modals, search inputs, hover tooltips) into top-level `App` or Redux hurt both maintainability and render speed?",
			CodeSnippet: `// Colocate modal open state inside <DeleteButtonWithModal />, not top-level <App />!`,
			Explanation: "- **State Colocation**: Keep local UI state (dropdown open, input draft, tooltip hover) inside the lowest component subtree that owns it so state changes only re-render that small subtree.\n" +
				"- **Lift State Up** only to the lowest common ancestor when two sibling components genuinely depend on synchronized state (e.g., search filter + results table).",
			Hints: []string{"Minimize re-render blast radius by keeping state near its consumers."},
		},
		{
			Slug:       "react-forwardref-useimperativehandle",
			Category:   models.CategoryReact,
			Title:      "`forwardRef` & `useImperativeHandle` (and React 19 `ref` Prop)",
			Difficulty: "medium",
			Language:   "react",
			Tags:       []string{"refs", "components", "api"},
			Summary:    "Restrict exposed imperative methods (`focus()`, `scrollToTop()`) instead of leaking raw DOM nodes.",
			Prompt:     "When should you wrap a child component with `useImperativeHandle` rather than forwarding the raw `<input>` DOM node directly?",
			CodeSnippet: `useImperativeHandle(ref, () => ({
  focusInput: () => inputRef.current?.focus(),
}), []);`,
			Explanation: "- **`useImperativeHandle`** lets a child expose a narrow, encapsulated imperative API (`{ focusInput, reset }`) rather than giving parent components unrestricted access to mutate raw DOM attributes/styles.\n" +
				"- Note: Prior to React 19, function components needed `React.forwardRef((props, ref) => ...)` to accept `ref`; in React 19+, `ref` can be passed as a regular prop.",
			Hints: []string{"Focus on encapsulating internal DOM details behind a narrow imperative contract."},
		},
		{
			Slug:       "react-immutability-shallow-comparison",
			Category:   models.CategoryReact,
			Title:      "Why React Requires Immutable State Updates (`Object.is`)",
			Difficulty: "easy",
			Language:   "react",
			Tags:       []string{"state", "immutability", "bugs"},
			Summary:    "Why `items.push(x); setItems(items);` silently skips re-rendering.",
			Prompt:     "A developer writes `user.name = 'Ada'; setUser(user);` and the UI never updates. Explain why and show the immutable update.",
			CodeSnippet: `// Bug: same object reference -> Object.is(prev, next) is true -> bailout!
// Fix: create a new object/array reference:
setUser((prev) => ({ ...prev, name: 'Ada' }));`,
			Explanation: "React compares previous and next state using **`Object.is(prevState, nextState)`** (reference equality for objects/arrays).\n" +
				"- Mutating an array/object in-place and passing the same reference back makes `Object.is` return `true`, so React assumes nothing changed and **skips the re-render**!\n" +
				"- Always create new references (`{ ...prev, field: val }`, `[...prev, item]`, `.map()`, `.filter()`, or `structuredClone`).",
			Hints: []string{"React checks `Object.is(prev, next)` rather than deep-diffing objects."},
		},
		{
			Slug:       "react-testing-library-principles",
			Category:   models.CategoryReact,
			Title:      "Testing React Components Effectively (React Testing Library)",
			Difficulty: "easy",
			Language:   "react",
			Tags:       []string{"testing", "accessibility", "best-practices"},
			Summary:    "Query by accessible roles/labels (`getByRole`), test user-observable behavior, and avoid testing internal state.",
			Prompt:     "Why does React Testing Library prefer `screen.getByRole('button', { name: /submit/i })` over CSS class selectors or testing component state internals?",
			CodeSnippet: `await userEvent.type(screen.getByLabelText(/email/i), 'dev@acme.io');
await userEvent.click(screen.getByRole('button', { name: /save/i }));
expect(await screen.findByText(/saved/i)).toBeInTheDocument();`,
			Explanation: "- Testing implementation details (hook internals, CSS class names) makes tests brittle during refactors while missing real UX/accessibility regressions.\n" +
				"- Querying via **`getByRole` / `getByLabelText`** exercises the app the way real users and screen readers interact with it, while `findBy*` / `waitFor` cleanly handles async UI updates.",
			Hints: []string{"Think about refactoring resilience and built-in accessibility checks."},
		},
	}
}
