---
title: 強制
---

紙の上では、自然数は実数であり、$\mathbb{N} \subseteq \mathbb{Z} \subseteq \mathbb{Q} \subseteq \mathbb{R} \subseteq \mathbb{C}$ です。 Lean ではこれら 5 つのタイプがあり、そのうちの 2 つを含む用語はありません。自然数`3 : ℕ`と実数`3 : ℝ`は別の用語です。あるタイプの用語が別のタイプが予期される場所で使用されている場合、Lean はタイプの間に関数を挿入します。このセクションでは、これらの関数と、ステートメント内で関数を動かす戦術を示します。

## 矢

```lean
#check fun (n : ℕ) => (n : ℝ)
set_option pp.coercions false in
#check fun (n : ℕ) => (n : ℝ)
#check @Nat.cast
```

```text
fun n => ↑n : ℕ → ℝ
fun n => n.cast : ℕ → ℝ
@Nat.cast : {R : Type u_1} → [NatCast R] → ℕ → R
```

型アクリプション `(n : ℝ)` は実数を要求します。 `n` という用語は自然数であるため、Lean は `Nat.cast` を挿入し、上矢印 `↑n` として出力します。 `pp.coercions false`ではLean機能が発揮されます。 `Nat.cast` はクラス `NatCast R` のプロジェクションであるため、`NatCast` のインスタンスを持つ各型は `ℕ` からの独自のキャストを持ちます。

::: definition def:cls-coercion (Coercion) {lean="none: a step of the elaborator, not a declaration"}
タイプ $\alpha$ からタイプ $\beta$ への**強制法**は、タイプ $\beta$ の用語が予期される場所でタイプ $\alpha$ の用語が使用される場合に、Lean が単独で挿入する関数 $\alpha \to \beta$ です。 Lean は、`Coe α β` や `NatCast β` などのクラスでインスタンス検索によってそれを見つけ、`↑` として表示します。
:::

Mathlib の数値は、このようなキャストの連鎖を形成します。 `pp.coercions false` では、Leanはそれぞれに次の名前を付けます。

```lean
set_option pp.coercions false in
#check fun (n : ℕ) => (n : ℤ)
set_option pp.coercions false in
#check fun (z : ℤ) => (z : ℚ)
set_option pp.coercions false in
#check fun (q : ℚ) => (q : ℝ)
set_option pp.coercions false in
#check fun (x : ℝ) => (x : ℂ)
#check fun (n : ℕ) => ((n : ℤ) : ℚ)
```

```text
fun n => n.cast : ℕ → ℤ
fun z => z.cast : ℤ → ℚ
fun q => q.cast : ℚ → ℝ
fun x => Complex.ofReal x : ℝ → ℂ
fun n => ↑↑n : ℕ → ℚ
```

最初の 3 つは `Nat.cast`、`Int.cast`、`Rat.cast` で、クラス `NatCast`、`IntCast`、`RatCast` の投影です。最後の行には 2 つの矢印があります。自然数は `ℤ` に進み、次に `ℚ` に進みます。 `ℕ` から `ℚ` への直接キャストもあり、@fig:cls-coercion-arrows は 2 つの方法が一致していることを示しています。

::: figure fig:cls-coercion-arrows {fig=f4-cls-coercion-arrows width=1.0}
Mathlib の数値型間のキャスト。Lean が各矢印に挿入する関数を使用します。上の曲線矢印は `ℕ` から `ℚ` へのダイレクト キャストで、下の矢印は `ℤ` から `ℝ` へのダイレクト キャストです。補題 `Int.cast_natCast` は、最初のパスが `ℤ` を通るパスに等しいことを示し、`Rat.cast_intCast` は 2 番目のパスが `ℚ` を通るパスに等しいことを示します。
:::

```lean
#check @Int.cast_natCast
#check @Rat.cast_intCast
example (n : ℕ) : ((n : ℤ) : ℝ) = n := Int.cast_natCast n
```

```text
@Int.cast_natCast : ∀ {R : Type u_1} [inst : AddGroupWithOne R] (n : ℕ), ↑↑n = ↑n
@Rat.cast_intCast : ∀ {α : Type u_1} [inst : DivisionRing α] (n : ℤ), ↑↑n = ↑n
```

これらは定義ではなく方程式であるため、証明ではこれらを使用する必要があります。 $\mathbb{N} \subseteq \mathbb{Z}$ は両側を同じ番号にするため、紙の上ではこのステップが表示されることはありません。

一般的なクラスは `Coe` で、クラス `CoeFun` は項を関数として機能させます。

```lean
#check @Coe
#check @CoeFun
```

```text
Coe : semiOutParam (Sort u_1) → Sort u_2 → Sort (max (max 1 u_1) u_2)
CoeFun : (α : Sort u_1) → outParam (α → Sort u_2) → Sort (max (max 1 u_1) u_2)
```

線形マップ `f : ℝ →ₗ[ℝ] ℝ` はセクション 4.2 で示したように構造体ですが、関数の場合は `f 3` と書きます。 Lean は、構造体から関数を取り出す強制法 `DFunLike.coe` を挿入します。

```lean
set_option pp.coercions false in
#check fun (f : ℝ →ₗ[ℝ] ℝ) => f 3
```

```text
fun f => DFunLike.coe f (OfNat.ofNat 3) : (ℝ →ₗ[ℝ] ℝ) → ℝ
```

同じメカニズムにより、サブタイプがその基本タイプに変換されます。`x : {n : ℕ // Even n}` の場合、用語 `(x : ℕ)` は `x.val` になります。

## キャストと運営

自然数に関する記述では、多くの場合、除算や根をとるために証明に実数が必要になります。次に、ステートメントの各操作はキャストを通過する必要があります。加算により次のことが行われます。

::: proposition prop:cls-cast-add (The cast respects addition) {lean="none: Mathlib's Nat.cast_add"}
$R$ を、1 と加法モノイドを形成する 0 と 1 の加算を持つ型とします。すべての自然数 $m$ および $n$、$R$ の $\uparrow(m + n) = \uparrow m + \uparrow n$。
:::

::: proof
キャストは再帰によって定義されます: $\uparrow 0 = 0$ および $\uparrow(n + 1) = \uparrow n + 1$。 $n$ で誘導を使用します。 $n = 0$ の場合、$\uparrow 0 = 0$ と $0$ は加算の右側であるため、両側は $\uparrow m$ になります。ステップ $\uparrow(m + (n + 1)) = \uparrow((m + n) + 1) = \uparrow(m + n) + 1 = \uparrow m + \uparrow n + 1 = \uparrow m + \uparrow(n + 1)$ では、3 番目のステップに仮説があり、最後のステップに結合性があります。
:::

Mathlib ではこれを `Nat.cast_add` と表現します。

```lean
#check @Nat.cast_add
example (m n : ℕ) : ((m + n : ℕ) : ℝ) = m + n := Nat.cast_add m n
```

```text
@Nat.cast_add : ∀ {R : Type u_1} [inst : AddMonoidWithOne R] (m n : ℕ), ↑(m + n) = ↑m + ↑n
```

乗算、累乗、順序、その他のキャストにはそのような補題があります。名前を付けることはほとんどありません。戦術 `push_cast` は、それらすべてを使用して、キャストを内側、変数に向かって移動します。戦術 `norm_cast` は、キャストを外側に移動させて、可能であればゴールを閉じます。また、`exact_mod_cast h` は、キャストまでの `h` であるゴールを閉じます。

```lean
example (m n : ℕ) : ((m + n : ℕ) : ℝ) = m + n := by push_cast; ring
example (a b : ℕ) : ((a * b : ℕ) : ℝ) = (a : ℝ) * b := by norm_cast
example (m n : ℕ) (h : (m : ℝ) < n) : m < n := by exact_mod_cast h
```

3 番目の例はよくあるケースです。`ℝ` で証明された事実が `ℕ` に持ち戻されます。自然数のキャストは順序が保持され、1 対 1 であるため、`exact_mod_cast` は両側からそれを削除できます。

## 引き算

1 つの操作はキャストを経由しません。 `ℕ` では、減算はゼロで停止するため、`5 - 7 = 0` は次のようになります。

```lean
#eval ((5 - 7 : ℕ) : ℤ)
#eval (5 - 7 : ℤ)
```

```text
0
-2
```

`b - a` のキャストは、`a ≤ b` の場合のみ `↑b - ↑a` になります。 `push_cast` は、仮説を与えるときにこの事実を使用します。

```lean
example (a b : ℕ) (h : a ≤ b) : ((b - a : ℕ) : ℝ) = b - a := by push_cast [h]; ring
```

仮説がなければ、ステートメントは偽である可能性があるため、キャストは動きません。 $n = 0$ の場合、以下の左側は $-1$、右側は $0$ です。

```text
example (n : ℕ) : (n - 1 : ℤ) = ((n - 1 : ℕ) : ℤ) := by
  push_cast
```

```text
error: unsolved goals
n : ℕ
⊢ ↑n - 1 = ↑(n - 1)
```

残る目標はステートメントであり、`n` のキャストは移動され、`n - 1` のキャストはそのまま残ります。キャストによるゴールが閉じない場合は、まず自然数の引き算または割り算を探します。

::: check chk:cls-coercions
1. Lean は `n : ℕ` の `((n : ℤ) : ℚ)` にどのような機能を挿入しますか?
2. `f 3` が構造体である線形マップ `f` に対して機能するのはなぜですか?
3. `a b : ℕ` の場合、`((b - a : ℕ) : ℝ) = b - a` が真になるのはいつですか?
:::
