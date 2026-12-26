---
title: プログラム内のモナド
---

Moggi は、モナドの Kleisli カテゴリが [@moggi1991] 効果を持つプログラムのモデルであることに気付きました。 $X$ で入力を受け取り、失敗したり、状態を選択したり、変更したりする可能性があるプログラムは、射 $X \to T(Y)$ です。プログラムを次々と実行するのがクライスリ作曲です。 Wadler は、このアイデアを関数型プログラミング [@wadler1995] のスタイルに変えました。

## クライスリ射としてのプログラム

クライスリ射 $k \colon X \to T(Y)$ をプログラムとして記述し、要素 $m \in T(X)$ を $X$ の値を生成する計算として記述します。プログラミング言語は、$m \gg\!= k$ と書かれたバインド操作を使用します。
$$ m \gg\!= k = \mu_Y(T(k)(m)) , \qquad \mathrm{return} = \eta . $$
したがって、$g \circ_T f$ は $x$ を $f(x) \gg\!= g$ に送信します。 Kleisli カテゴリの法則は、バインドの 3 つのルールになります。
$$ \mathrm{return}(a) \gg\!= k = k(a) , \qquad m \gg\!= \mathrm{return} = m , \qquad (m \gg\!= k) \gg\!= h = m \gg\!= (x \mapsto k(x) \gg\!= h) . $$
このスタイルのプログラムでは、$\mu$ については決して言及しません。逆に、bind と return はモナド $T(f)(m) = m \gg\!= (\eta \circ f)$ と $\mu_X(M) = M \gg\!= 1_{T(X)}$ を決定します。 3 つの例が続きます。

1. *たぶん。* $0$ で失敗する師団は、マップ $\mathbb{N} \times \mathbb{N} \to \mathbb{N} + 1$ です。バインドは最初の失敗で停​​止します。これはプログラム言語で言えば @prop:mnd-maybe-partial です。
2. *リスト* すべての答えを返すプログラムは、マップ $X \to Y^\ast$ です。バインドは各回答に対して次のプログラムを実行し、結果を連結します。
3. *状態。* 状態のセット $S$ を修正します。状態を読み書きするプログラムはマップ $X \to (Y \times S)^S$ です。次のパートでは、このモナドについて説明します。

## 状態モナド

@prop:adj-exponential により、$- \times S$ は $\mathsf{Set}$ 上の $(-)^S$ に隣接したままになります。 @thm:mnd-from-adjunction により、$T(X) = (X \times S)^S$ はモナドです。ユニットは $x$ を関数 $s \mapsto (x, s)$ に送信し、状態を保持します。 Counit は状態で関数を評価するため、$\mu_X$ は $p \colon S \to T(X) \times S$ を関数 $s \mapsto p_1(s)(p_2(s))$ に送信します。つまり、$p$ を実行し、新しい状態で返されたプログラムを実行します。パッケージ `monad` は、Go 関数を使用してこのモナドを作成します。

```go file=examples/F6/monad/monad.go region=state
// State is a program that reads a state of type S and returns a value of
// type A and a new state.
type State[S, A any] func(S) (A, S)

// Return is the unit: it returns a and keeps the state.
func Return[S, A any](a A) State[S, A] {
    return func(s S) (A, S) { return a, s }
}

// Bind runs p, then runs k on its value: the Kleisli composite.
func Bind[S, A, B any](p State[S, A], k func(A) State[S, B]) State[S, B] {
    return func(s S) (B, S) {
        a, s1 := p(s)
        return k(a)(s1)
    }
}

// Tick returns the counter and adds one to it.
func Tick() State[int, int] {
    return func(n int) (int, int) { return n, n + 1 }
}
```

関数 `Label` は、`Tick` を使用してリストのメンバーに番号を付けます。状態 $5$ から、リスト $[a, b, c]$ に $[5{:}a, 6{:}b, 7{:}c]$ というラベルを付け、状態 $8$ を残します。テストではこれを確認し、$0$ からの 2 ティックが状態 $2$ の $1$ を返すことを確認します。

プログラミングのさらに 3 つのモナドは次のとおりです。モノイド $M$ のライター モナド $M \times -$ は、@def:mnd-monad に続く 3 番目のインスタンスであり、ログを収集します。リーダーモナド $X \mapsto X^R$ は、固定環境 $r \in R$ を各プログラムに渡します。継続モナド $X \mapsto R^{(R^X)}$ は、$R^{(-)} \colon \mathsf{Set} \to \mathsf{Set}^{\mathrm{op}}$ とその反対の付加から生じます。

## Leanのモナド {#sec:mnd-link-f4 link=F4}

このセクションはその章を F4 にリンクしており、本の残りの部分はそれに依存しません。 Lean では、`Monad` は関数 `m : Type → Type` の [[type-class|type class]] (F4、@def:cls-type-class) です。 $\eta$である`pure`と、`>>=`と書かれる`bind`があります。 `do` 表記はバインドのチェーンを記述する方法です。各行 `let x ← e` は `e` をブロックの残りの部分にバインドします。 `Option` はおそらくモナドです。 `List` はリスト モナドで、その `Monad` インスタンスは Mathlib の `Mathlib.Data.List.Monad` にあります。

```lean
def safeDiv (a b : Nat) : Option Nat :=
  if b = 0 then none else some (a / b)

def twoSteps (a b c : Nat) : Option Nat := do
  let x ← safeDiv a b
  let y ← safeDiv x c
  pure (x + y)

example : twoSteps 100 5 2 = some 30 := rfl
example : twoSteps 100 0 2 = none := rfl
example : ([1, 2] >>= fun x => [x, 10 * x]) = [1, 10, 2, 20] := rfl
```

状態モナドは `StateM S` で、状態の読み取りと書き込みには `get` と `set` を使用します。 Goパッケージのラベル付けプログラムはこれになります。

```lean
def tick : StateM Nat Nat := do
  let n ← get
  set (n + 1)
  pure n

def label : List String → StateM Nat (List (Nat × String))
  | [] => pure []
  | x :: xs => do
    let n ← tick
    let rest ← label xs
    pure ((n, x) :: rest)

example : (label ["a", "b", "c"]).run' 5 = [(5, "a"), (6, "b"), (7, "c")] := rfl
```

クラス `Monad` には法則が含まれていません。クラス `LawfulMonad` はそれらを追加し、バインドの 3 つのルールは定理 `pure_bind`、`bind_pure`、および `bind_assoc` です。 `Option` および `List` の [[instance|instances]] は、`import Mathlib.Data.List.Monad` の後の 2 番目のインスタンス検索によって見つかります。 Kleisli コンポジットは演算子 `>=>` です。

```lean
example {m : Type → Type} [Monad m] [LawfulMonad m] {α β γ : Type}
    (x : m α) (f : α → m β) (g : β → m γ) :
    (x >>= f >>= g) = (x >>= fun a => f a >>= g) :=
  bind_assoc x f g

example : (safeDiv 100 >=> fun x => safeDiv x 2) 5 = some 10 := rfl
```

Lean `Monad` は、バインド形式の型カテゴリのモナドです。 Mathlib はこれを @def:mnd-monad と `CategoryTheory.ofTypeMonad` の意味でモナドに変換し、`kleisliCatEquivKleisli` は 2 つの Kleisli カテゴリを識別します。

::: check chk:mnd-programs
1. バインドとリターンの観点からリストモナドに対して $T(f)$ を記述し、$[1, 2]$ 上の $f(x) = x + 1$ に対して計算します。
2. $S = \mathbb{N}$ を持つ状態モナドの場合、$\mathrm{Tick} \gg\!= (n \mapsto \mathrm{Tick})$ は状態 $3$ から何を返しますか?また新しい状態は何ですか?
3. Lean の `Option` モナドで `twoSteps 7 2 0` を計算します。
:::
