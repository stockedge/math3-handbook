---
title: 「パターンマッチングからリカーサーへ」
---

Lean ユーザーは、より小さな引数を再帰呼び出しするパターン マッチングによって関数を定義します。 Lean は定義をリカーサーから構築された用語に変換するため、カーネルはリカーサーと ι ステップのみをチェックします。このセクションでは、構造再帰 ([[structural-recursion|structural recursion]]) と十分に根拠のある再帰の翻訳に従います。

## `brecOn` による構造再帰

マッチングにより定義を取得します

```lean
def double : Nat → Nat
  | 0 => 0
  | n + 1 => double n + 2
#print double   -- def double : ℕ → ℕ := fun x => Nat.brecOn x double._f
```

そして、Leanが途中で作成した関数 `double._f` を出力します (@fig:indt-compile)。再帰呼び出し `double n` は、`x : Nat.below (n + 1)` の最初のエントリである `x.1` になりました。タイプ `Nat.below` はリカーサによって `Nat.rec PUnit (fun n n_ih => motive n ×' n_ih)` として定義されるため、`Nat.below n` は `n - 1`、...、`0` での関数の値を保持します。 `Nat.brecOn` は、`Nat.rec` の 1 パスによって、そのタプルとともに `n` の値を計算し、一致は `Nat.casesOn` になります。

::: figure fig:indt-compile {fig=f7-indt-compile width=1.0}
マッチングによる定義と、そこから Lean が作成する再帰項。再帰呼び出し `double n` はテーブル `x : Nat.below (n + 1)` の最初のエントリ `x.1` となり、`Nat.brecOn` は `Nat.rec` だけテーブルを埋めます。
:::

テーブルにはすべての小さい数値の値が保持されているため、呼び出しは複数のコンストラクターによってダウンする可能性があります。リストの場合、`List.below l` は `List.rec PUnit (fun head tail tail_ih => motive tail ×' tail_ih) l`、つまり `l` のすべての末尾の値です。

::: proposition prop:indt-compile (リカーサーによる構造的再帰)
`motive : List α → Sort v` と `F : (l : List α) → List.below l → motive l` とします。 $\mathit{go} : (l : \mathrm{List}\,\alpha) \to \mathrm{motive}\,l \times \mathrm{List.below}\,l$ を `List.rec` で定義します。
$$ \mathit{go}\,[\,] = \langle F\,[\,]\,(), () \rangle, \qquad \mathit{go}\,(x :: t) = \langle F\,(x :: t)\,(\mathit{go}\,t),\ \mathit{go}\,t \rangle, $$
$g\,l$ を $\mathit{go}\,l$ の最初のエントリとします。 $b_{[\,]} = ()$ と $b_{x :: t} = \langle g\,t, b_t \rangle$ にしましょう。次に、ι ステップと射影によって、コンストラクターによって与えられた各リスト $l$ に対して、$\mathit{go}\,l$ は $\langle g\,l, b_l \rangle$ に縮小されます。
$$ g\,l \equiv F\,l\,b_l. $$
:::

::: proof
$\mathit{go}\,(x :: t)$ の 2 番目のエントリは $\mathrm{motive}\,t \times \mathrm{List.below}\,t$ 型を持ち、これは 1 ι ステップによる $\mathrm{List.below}\,(x :: t)$ であるため、定義には型があります。 $l$の長さの帰納法で$\mathit{go}\,l \equiv \langle g\,l, b_l \rangle$を証明します。 $[\,]$ の場合、ι ルールにより $\mathit{go}\,[\,] \equiv \langle F\,[\,]\,(), () \rangle$ (最初のエントリは $g\,[\,]$) と $b_{[\,]} = ()$ が与えられます。 $x :: t$ の場合、ι ルールにより $\mathit{go}\,(x :: t) \equiv \langle F\,(x :: t)\,(\mathit{go}\,t), \mathit{go}\,t \rangle$ が得られ、仮説により $\mathit{go}\,t \equiv \langle g\,t, b_t \rangle = b_{x :: t}$ が得られます。したがって、最初のエントリは $g\,(x :: t) \equiv F\,(x :: t)\,b_{x :: t}$ で、2 番目のエントリは $b_{x :: t}$ です。
:::

::: lean prop:indt-compile
:::

したがって、再帰呼び出しが引数の末尾に到達する定義は、適切な $F$ に対して $g$ になります。 $k$ 番目の末尾の呼び出しは、$k - 1$ が 2 番目のエントリにステップインした後、$b$ の最初のエントリを読み取ります。 Leanはこのようにして`List.brecOn`を構築します。のために

```lean
def alt : List Int → Int
  | [] => 0
  | [a] => a
  | a :: b :: l => a - b + alt l
example : alt [5, 3, 2] = 4 := rfl
```

呼び出し `alt l` は `a :: b :: l` の 2 番目の末尾にあり、`#print alt._f` はそれを `x.2.1` として表示します。 `rfl` は、各ステップが ι ステップまたは投影であるため機能します。

## 十分に根拠のある再帰

`n` の 2 進数の数は、コンストラクターによって構築される `n` の一部ではない `n / 2` 上でそれ自体を呼び出します。 Lean は減少する測度を求め、ℕ に関する `<` の十分な根拠に基づいて関数を構築します。

```lean
def bits (n : Nat) : Nat :=
  if n = 0 then 0 else bits (n / 2) + 1
termination_by n
decreasing_by omega
example : bits 6 = 3 := by simp [bits]
```

ここで、`#print bits` は `@[irreducible] def bits : ℕ → ℕ := WellFounded.Nat.fix ...` を示し、`rfl` も `decide` も `bits 6 = 3` を証明しません。 `simp` は、Lean が証明した方程式を定義に使用します。その理由は、十分に根拠のある関係の背後にある述語、つまりアクセシビリティにあります。

```text
inductive Acc {α : Sort u} (r : α → α → Prop) : α → Prop where
  | intro (x : α) (h : (y : α) → r y x → Acc r y) : Acc r x
```

要素は、その下にあるすべての要素がアクセス可能である場合にアクセス可能であり、`WellFounded r` はすべての要素がアクセス可能であると示します。 `Acc r x` の証明は、ルート `x` と、`r y x` (@fig:indt-acc) を持つ各 `y` のサブツリー `Acc r y` を持つツリーです。

::: figure fig:indt-acc {fig=f7-indt-acc width=1.0}
ℕ の `<` の下にある 3 のアクセシビリティ ツリー。各ノード $n$ には各 $m < n$ への分岐があり、各分岐はリーフ 0 で終了します。`Acc` のリカーサはツリーに沿って再帰します。
:::

::: proposition prop:indt-acc (アクセシビリティに関する再帰)
`r : α → α → Prop` と `C : α → Sort v` とします。
1. `Acc r x` の場合、すべての $i$ に対して $r\,x_{i+1}\,x_i$ を伴うシーケンス $x = x_0, x_1, x_2, \dots$ は存在しません。
2. $\mathit{wf} : \mathrm{WellFounded}\,r$ と $F : (x : \alpha) \to ((y : \alpha) \to r\,y\,x \to C\,y) \to C\,x$ とします。次に、証明 $\mathit{wf}\,x$ にケース $\lambda x\,h\,\mathit{ih}.\,F\,x\,\mathit{ih}$ を適用した `Acc.rec` によって与えられる関数 $\mathit{fix}$ は、次の条件を満たします。
$$ \mathit{fix}\,x = F\,x\,(\lambda y\,\_.\,\mathit{fix}\,y) $$
すべての $x$ に対して、命題的等価として。
:::

::: proof
1. 「$x$ からは降順シーケンスが開始されない」という趣旨で、`Acc.rec` を `Prop` に使用します。 `intro x h ih` の場合、$x$ からのシーケンスには $r\,x_1\,x$ があり、$\mathit{ih}\,x_1$ は、$x_1$ から始まる降順シーケンスはありませんが、$x_1, x_2, \dots$ は 1 つであることを示します。
2. $a : \mathrm{Acc}\,r\,x$ を $\phi\,x\,a = \mathrm{Acc.rec}\,(\lambda x\,h\,\mathit{ih}.\,F\,x\,\mathit{ih})\,a$ と書くと、$\mathit{fix}\,x = \phi\,x\,(\mathit{wf}\,x)$ になります。 `Acc` の ι ルールにより、$\phi\,x\,(\mathrm{intro}\,x\,h) \equiv F\,x\,(\lambda y\,p.\,\phi\,y\,(h\,y\,p))$ が得られます。 $a$ から `Prop` への場合分け分析によって、すべての $a : \mathrm{Acc}\,r\,x$ に対する $\phi\,x\,a = F\,x\,(\lambda y\,\_.\,\mathit{fix}\,y)$ を証明し、次に $a = \mathit{wf}\,x$ を取得します。 $a = \mathrm{intro}\,x\,h$ の場合、`Acc r y` の証明 $h\,y\,p$ と $\mathit{wf}\,y$ は定義上等しいです。これは、証明の無関係性がLeanの定義上の同等性の規則であるためです。したがって、$\lambda y\,p.\,\phi\,y\,(h\,y\,p) \equiv \lambda y\,\_.\,\mathit{fix}\,y$、そして ι ルールが主張を与えます。
:::

::: lean prop:indt-acc
:::

パート 2 の方程式はステップではなく定理です。`Acc` の ι 規則は証明 `intro x h` に対してのみ適用され、$\mathit{wf}\,x$ は `intro` に還元されない補題と公理を使用する可能性があります。 Lean には `WellFounded.fix` と方程式 `WellFounded.fix_eq` があり、上記の `bits` は ℕ のバリアントを使用します。手動で:

```lean
noncomputable def bits' : Nat → Nat :=
  WellFounded.fix (wellFounded_lt (α := Nat)) fun n r =>
    if h : n = 0 then 0 else r (n / 2) (Nat.div_lt_self (Nat.pos_of_ne_zero h) (by decide)) + 1
theorem bits'_eq (n : Nat) : bits' n = if n = 0 then 0 else bits' (n / 2) + 1 := by
  rw [bits', WellFounded.fix_eq]
  split <;> rfl
```

ここで、`rfl` は `bits' 6 = 3` では失敗しますが、`bits'_eq` と `decide` による 4 回の書き換えによってそれが証明されています。`alt` の構造的再帰はカーネル内で計算され、`bits'` の十分に根拠のある再帰はその方程式を通じてのみ行われます。したがって、Leanはそのような定義を還元不可能とマークし、構造的再帰を好みます。第 10 章は `Acc` に戻ります。これは、`Prop` に存在しますが、任意の `Sort` に除去される可能性があります。
