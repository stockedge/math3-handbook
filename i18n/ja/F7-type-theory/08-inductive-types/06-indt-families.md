---
title: 「帰納家族と構造」
---

ベクトルはその型にその長さを記録します。`Vec α 3` は長さ 3 のリストの型で、`cons` は `Vec α n` のベクトルを `Vec α (n + 1)` のベクトルに変換します。すべての `n` の型 `Vec α n` が、長さをインデックスとして一度に宣言されます。

::: definition def:indt-family (帰納的家族)
**帰納ファミリ**は宣言 `inductive T (p⃗ : P⃗) : (ı⃗ : I⃗) → Sort u` であり、そのコンストラクターは、コンストラクターごとに異なる可能性がある索引用語 $\vec{e}$ に対して $T\,\vec{p}\,\vec{e}$ を返します。パラメータ $\vec{p}$ は、各コンストラクターと各再帰引数で同じです。インデックス $\vec{\imath}$ は任意の値を取ることができ、その中に $T$ は存在しません。
:::

::: lean def:indt-family
:::

パラメーターは宣言全体で固定されており、インデックスはコンストラクターが構築するものの一部です。`Vec α n` では、型 `α` がパラメーターで、`n` がインデックスです。 @def:indt-positive はすでにインデックスを許可しており、@def:indt-recursor のレシピは 2 か所で変更されています。動機はインデックス $\mathrm{motive} : (\vec{\imath} : \vec{I}) \to T\,\vec{p}\,\vec{\imath} \to \mathrm{Sort}\,v$ を受け取り、各ケースはコンストラクターが指定するインデックスを使用して $\mathrm{motive}\,\vec{e}\,(c\,\vec{a})$ で終わります。 `Vec` の場合、`cons` の場合は、プログラムでも `#check @Vec.rec` でも同様に `(a : α) → {n : Nat} → (v : Vec α n) → motive n v → motive (n + 1) (Vec.cons a v)` になります。 @fig:indt-familiesは家族を描きます。

::: figure fig:indt-families {fig=f7-indt-families width=1.0}
ℕ を超えるタイプのファミリーとしての `Vec α n`。各番号 $n$ の上にはタイプ `Vec α n` があります。 `nil` は `Vec α 0` に到達し、`cons a` は各タイプを次の番号の上のタイプに移動します。
:::

この章では、`Vec` のほかに 2 つのファミリを使用します。 `Fin n` は `n` より下の数値を保持します。`zero` は `Fin (n + 1)` 内にあり、`succ` は `Fin n` から `Fin (n + 1)` を取得するため、`Fin 0` は空です。偶数述語 `Ev n` は、`Ev 0` の証明と `Ev n` から `Ev (n + 2)` へのステップを備えた命題のファミリーです。 Lean 独自の `Vector` は配列上の構造体であり、Mathlib の `Even n` は `∃ r, n = r + r` として定義されているため、この章では独自のものを宣言しています。

```lean
inductive Vec (α : Type) : Nat → Type where
  | nil : Vec α 0
  | cons (a : α) {n : Nat} (v : Vec α n) : Vec α (n + 1)
def Vec.head {α : Type} {n : Nat} : Vec α (n + 1) → α
  | .cons a _ => a

inductive Fin' : Nat → Type where
  | zero {n : Nat} : Fin' (n + 1)
  | succ {n : Nat} (i : Fin' n) : Fin' (n + 1)
example : Fin' 0 → False := fun i => nomatch i

inductive Ev : Nat → Prop where
  | zero : Ev 0
  | add_two (n : Nat) (h : Ev n) : Ev (n + 2)
example : Ev 4 := .add_two 2 (.add_two 0 .zero)
theorem not_ev_one : ¬ Ev 1 := fun h => nomatch h
```

`nil` にはインデックス `0` があり、引数にはインデックス `n + 1` があるため、関数 `Vec.head` には `nil` のケースがありません。 `nomatch` による証明は同じように機能します。`Fin'` のどのコンストラクターもインデックス 0 を与えず、`Ev` のどのコンストラクターもインデックス 1 を与えません。それぞれの背後に、不可能なインデックスで失敗する動機を持つ再帰関数があります。動機 `fun k _ => k ≠ 1` を持つ `Ev.rec` には、`zero` には $0 \ne 1$ が必要で、$n + 2 \ne 1$ には $n + 2 \ne 1$ が必要です。 `add_two n h`。 `Ev` から `Prop` への再帰は、ロジックのルール帰納です。

## 構造物

構造体は、コンストラクターが 1 つあり、再帰引数を持たない帰納型であり、その引数はフィールドです。

::: proposition prop:indt-projection (Projections) {lean="none: this library has only the case of two components, not the general number of components"}
`S` に再帰引数のない 1 つのコンストラクター $\mathrm{mk} : (a_1 : A_1) \to \cdots \to (a_m : A_m) \to S$ を持たせます。 $j = 1, \dots, m$ に対して、次のように定義します。
$$ \mathrm{proj}_j = \lambda s.\,S.\mathrm{rec}\,(\lambda a_1 \cdots a_m.\,a_j)\,s : (s : S) \to A_j[a_1 := \mathrm{proj}_1\,s, \dots, a_{j-1} := \mathrm{proj}_{j-1}\,s], $$
動機は $\lambda s.\,A_j[a_i := \mathrm{proj}_i\,s]$ です。次に、定義には、$s : S$ ごとに $\mathrm{proj}_j\,(\mathrm{mk}\,\vec{a}) \to_\iota a_j$ および $\mathrm{mk}\,(\mathrm{proj}_1\,s) \cdots (\mathrm{proj}_m\,s) = s$ というタイプがあります。
:::

::: proof
$j$ の誘導により。ケース $\lambda \vec{a}.\,a_j$ はタイプ $(\vec{a} : \vec{A}) \to A_j$ を持ち、リカーサーは $(\vec{a} : \vec{A}) \to A_j[a_i := \mathrm{proj}_i\,(\mathrm{mk}\,\vec{a})]$ を要求します。 $i < j$ の場合、前のステップで $\mathrm{proj}_i\,(\mathrm{mk}\,\vec{a}) \to_\iota a_i$ が与えられるため、2 つのタイプは定義上同等であり、$\mathrm{proj}_j$ にはそのタイプがあります。その ι ステップは $S.\mathrm{rec}\,(\lambda \vec{a}.\,a_j)\,(\mathrm{mk}\,\vec{a}) \to (\lambda \vec{a}.\,a_j)\,\vec{a} \to_\beta a_j$ です。最後のクレームでは、動機 $\lambda s.\,\mathrm{mk}\,(\mathrm{proj}_1\,s) \cdots (\mathrm{proj}_m\,s) = s$ を持つ命題にリカーサーを使用します。 $s = \mathrm{mk}\,\vec{a}$ では、左側は ι ステップで $\mathrm{mk}\,\vec{a}$ に減少するため、この場合は反射性による $\mathrm{mk}\,\vec{a} = \mathrm{mk}\,\vec{a}$ の証明となります。
:::

F4 の構造タイプ ([[構造タイプ|構造タイプ]]) は次のタイプです。Leanは投影をプリミティブにします。`#print Point.x` は `fun self => self.1` を示し、カーネルは上記の ι ステップと同様に、`(Point.mk x y).1` を `x` に削減します。 @prop:indt-projection の最後の主張は、定義上Leanに当てはまります。これは、構造の eta と呼ばれるルールです。

```lean
structure Point where
  x : Nat
  y : Nat
example (p : Point) : Point.mk p.x p.y = p := rfl
```
