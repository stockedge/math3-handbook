---
title: 商
---

F1、セクション 6.5 は、要素がクラスである同値関係 (@def:quotient-set) の商集合 $A/{\sim}$ を構築しました。同等の要素 (@prop:well-defined-quotient-map) に同じ値を与える場合、その関数は明確に定義されています。 Lean では、クラスは要素のセットではありません。商は、カーネルによって 4 つの定数で与えられる新しいタイプです。このセクションではそれらを示し、$n$ を法とする整数とそれを使用した有理数を構築します。

## Setoid と商の型

::: definition def:sfq-setoid (Setoid) {lean="none: the class Setoid of Lean core"}
タイプ `α` の **setoid** は、用語 `s : Setoid α` です。関係 `s.r : α → α → Prop` と同値関係である証明 `s.iseqv` を保持します。 `a b : α` の場合、`a ≈ b` という表記は `s.r a b` を意味します。
:::

::: definition def:sfq-quotient-type (Quotient type) {lean="none: the constants Quot and Quotient of Lean core"}
`α` 上の setoid `s` の場合、**商タイプ** `Quotient s` は、マップ `Quotient.mk s : α → Quotient s` を持つタイプです。 `a b : α` の場合、ルール `Quotient.sound` により、`a ≈ b` から `Quotient.mk s a = Quotient.mk s b` が得られます。
:::

`Quotient.mk s a` という用語は、F1 のクラス $[a]$ の役割を果たし、`⟦a⟧` とも書かれます。ルール `Quotient.sound` は、同等の要素は同等のクラスを与えると規定しています。その逆の `Quotient.exact` も成り立ちます。`⟦a⟧ = ⟦b⟧` から `a ≈ b` が得られます。定義では、`Quotient s` は `Quot s.r` であり、タイプ `Quot` はカーネルのプリミティブの 1 つです。

```lean
#print Quot
#check @Quot.mk
#check @Quot.ind
#print Quot.lift
#check @Quot.sound
```

```text
Quotient primitive Quot.{u} : {α : Sort u} → (α → α → Prop) → Sort u
@Quot.mk : {α : Sort u_1} → (r : α → α → Prop) → α → Quot r
@Quot.ind : ∀ {α : Sort u_1} {r : α → α → Prop} {β : Quot r → Prop}, (∀ (a : α), β (Quot.mk r a)) → ∀ (q : Quot r), β q
Quotient primitive Quot.lift.{u, v} : {α : Sort u} →
  {r : α → α → Prop} → {β : Sort v} → (f : α → β) → (∀ (a b : α), r a b → f a = f b) → Quot r → β
@Quot.sound : ∀ {α : Sort u_1} {r : α → α → Prop} {a b : α}, r a b → Quot.mk r a = Quot.mk r b
```

最初の 4 つは計算ルールを持つ定数で、Lean はそれらを商の型で加算します。 5 番目の `Quot.sound` は公理であり、セクション 3.7 (@def:tac-standard-axioms) の 3 つのうちの 1 つです。 `Quot.ind` は、商の各項がクラス `Quot.mk r a` であることを示しているため、すべてのクラスのプロパティはすべての要素のプロパティから得られます。

## 商に関する関数

::: definition def:sfq-quotient-lift (Quotient lift) {lean="none: the constant Quotient.lift of Lean core"}
`s` を `α` の setoid とし、`f : α → β` とし、`h` が `∀ a b, a ≈ b → f a = f b` を証明するようにします。 **商リフト** `Quotient.lift f h : Quotient s → β` は、すべての `a` の `Quotient.lift f h ⟦a⟧ = f a` を含むマップです。
:::

`h` の証明は、`f` がクラス上で適切に定義されているという条件です。 Lean はマップを与える前にそれを要求するため、明確に定義されていない商に関する関数はまったく作成できません。 @fig:sfq-quotient-lift はマップの三角形を示します。

::: figure fig:sfq-quotient-lift {fig=f4-sfq-quotient-lift width=1.0}
商に関する関数。タイプ `α` は setoid `s` の 3 つのクラスに分割され、`Quotient.mk` は各要素をそのクラスに送信します。マップ `f` は各クラスで一定です。リフトは各クラスを共通の値に送信し、三角形は交換します。最初は `Quotient.mk`、次にリフトは `f` です。
:::

::: theorem thm:sfq-lift (商の普遍的な性質)
`f : α → β` を `s` のクラスで定数とします。次に、すべての `a : α` に対して、`g ⟦a⟧ = f a` を持つ `g : Quotient s → β` が 1 つだけ存在します。
:::

::: proof
存在: `g = Quotient.lift f h` と `g ⟦a⟧ = f a` は揚力の計算規則により成り立ちます。一意性: `g` にプロパティを持たせます。関数拡張性によって、`g q` とリフトが各 `q` で一致することを示すだけで十分であり、`Quot.ind` によって、各 `⟦a⟧` でそれが一致することを示すだけで十分です。両方とも`f a`があります。 ∎
:::

Lean の一意性の証明は次の 3 行です。

```lean
theorem F4.lift_unique {α β : Type} (s : Setoid α) (f : α → β)
    (h : ∀ a b, a ≈ b → f a = f b) (g : Quotient s → β)
    (hg : ∀ a, g (Quotient.mk s a) = f a) : g = Quotient.lift f h := by
  funext q
  induction q using Quotient.ind with
  | _ a => exact hg a
```

`#print axioms F4.lift_unique` は `[Quot.sound]` をレポートします。セクション 8.7 で説明されているように、この公理は `funext` から来ています。

## nを法とする整数

こちらはLeanのF1の@ex:rel-integers-mod-n。この関係は剰余の等価であり、@prop:pc-same-remainder による合同です。

```lean
def F4.modRel (n : ℤ) : Setoid ℤ where
  r a b := a % n = b % n
  iseqv := ⟨fun _ => rfl, fun h => h.symm, fun h1 h2 => h1.trans h2⟩

def F4.Mod (n : ℤ) : Type := Quotient (F4.modRel n)

def F4.Mod.mk (n : ℤ) (a : ℤ) : F4.Mod n := Quotient.mk (F4.modRel n) a
```

証明 `iseqv` は、それぞれ `=` の同じ特性から、反射性、対称性、推移性を示します。 @fig:sfq-zmod は $n = 5$ のクラスを描画します。

::: figure fig:sfq-zmod {fig=f4-sfq-zmod width=0.6}
$-5$ から $9$ までの整数は、5 つの数字ごとに 1 回転するスパイラル上にあります。 1 つのレイの数値は 5 を法とする同じ剰余を持つため、各レイは `F4.modRel 5` のクラスになります。クラス `⟦2⟧` は、$-3$、$2$、および $7$ を保持します。
:::

クラスの否定は否定のクラスです。 `fun a => F4.Mod.mk n (-a)` を持ち上げるには、合同な数が合同な否定を持つことを証明します。

```lean
def F4.Mod.neg {n : ℤ} : F4.Mod n → F4.Mod n :=
  Quotient.lift (fun a => F4.Mod.mk n (-a)) (by
    intro a b h
    apply Quotient.sound
    exact Int.ModEq.neg h)

example : F4.Mod.neg (F4.Mod.mk 5 2) = F4.Mod.mk 5 3 := Quotient.sound rfl
example (n a : ℤ) : F4.Mod.neg (F4.Mod.mk n a) = F4.Mod.mk n (-a) := rfl
```

`apply Quotient.sound` の次の目標は `-a ≈ -b`、つまり `-a % n = -b % n` です。これは、`Int.ModEq` の定義によれば `Int.ModEq n (-a) (-b)` であるため、補題 `Int.ModEq.neg` で閉じられます。最初の例では、`⟦-2⟧` と `⟦3⟧` は関係によってのみ等しいため、`Quotient.sound` が必要です。 2 つ目は `rfl` によって成立します。リフトはクラスで計算されます。加算などの2クラスの関数の場合、Leanは`Quotient.lift₂`を持ち、@exr:sfq-mod-addがそれを要求します。

すべての関数が明確に定義されているわけではありません。 `ℤ` 上のマップ `fun a => a` はクラス上で一定ではなく、`Quotient.lift` が必要とする証明は `a % n = b % n → a = b` の証明になりますが、これは誤りです。これがF1の@ex:rel-not-well-definedの状況です。各クラスの要素を選択するマップは、クラスのすべてのメンバーに対して同じ要素を選択する必要があります。残りの`fun a => a % n`はこれをして持ち上げます。

Mathlib は、このように $n$ を法とする整数を定義しません。 `ZMod n` をケース別に定義します。

```lean
#print ZMod
```

```text
def ZMod : ℕ → Type :=
fun x =>
  match x with
  | 0 => ℤ
  | n.succ => Fin (n + 1)
```

したがって、`ZMod 5` は、算術モジュロ 5 を使用した `Fin 5` であり、次のように計算されます。 `#eval (3 : ZMod 5) + 4` は、`2` を出力します。商の構築と型 `ZMod n` は等価性によってリンクされています。Mathlib には `Int.quotientZMultiplesNatEquivZMod` があり、これは $n$ と `ZMod n` の倍数による `ℤ` の商を識別します。私たちの商材から `ZMod n` までのマップもリフトアップされています。

```lean
def F4.Mod.toZMod (n : ℕ) : F4.Mod n → ZMod n :=
  Quotient.lift (fun a => (a : ZMod n)) (by
    intro a b h
    exact (ZMod.intCast_eq_intCast_iff' a b n).2 h)
```

## 理論的根拠

F1 は有理数をペアのクラス (@def:rat-pair) として構築しました。 Lean では、ゼロ以外の 2 番目のエントリを持つペアは構造体であり、関係は外積です。

```lean
structure F4.Frac where
  num : ℤ
  den : ℤ
  den_ne : den ≠ 0

def F4.fracRel : Setoid F4.Frac where
  r p q := p.num * q.den = q.num * p.den
  iseqv := by
    refine ⟨fun p => rfl, fun h => h.symm, ?_⟩
    intro p q r h1 h2
    have hq := q.den_ne
    have : (p.num * r.den) * q.den = (r.num * p.den) * q.den := by
      linear_combination r.den * h1 + p.den * h2
    exact mul_right_cancel₀ hq this

def F4.Q : Type := Quotient F4.fracRel
```

推移性の証明は F1 の証明です。非ゼロ `q.den` と `mul_right_cancel₀` を乗算し、結合し、キャンセルします。ステップ「結合」は 1 つの `linear_combination` です (セクション 7.3)。 @fig:sfq-rationals はクラスを線で表示します。

::: figure fig:sfq-rationals {fig=f4-sfq-rationals width=0.6}
$(b, a)$ 点で描画された `F4.Frac` のペア `⟨a, b, _⟩`。 2 つのペアは、それらの点が原点を通る 1 つの線上にある場合、`F4.fracRel` によって関連付けられるため、各線は `F4.Q` のクラスになります。 $1/2$、$2$、$-1$の線が描かれています。 `den_ne` は $b = 0$ を除外するため、破線の縦軸上にペアはありません。
:::

Mathlib の有理数としての分数の値は明確に定義されており、証明により分母が明確になります。

```lean
def F4.Q.toRat : F4.Q → ℚ :=
  Quotient.lift (fun p => (p.num : ℚ) / p.den) (by
    intro p q h
    have h' : p.num * q.den = q.num * p.den := h
    have hp : (p.den : ℚ) ≠ 0 := by exact_mod_cast p.den_ne
    have hq : (q.den : ℚ) ≠ 0 := by exact_mod_cast q.den_ne
    rw [div_eq_div_iff hp hq]
    exact_mod_cast h')
```

分子は明確に定義されていません。 $(1, 2)$ と $(2, 4)$ のペアは関連しており、分子が異なります。

```lean
example : ¬ ∀ p q : F4.Frac, F4.fracRel.r p q → p.num = q.num := by
  intro h
  have := h ⟨1, 2, by norm_num⟩ ⟨2, 4, by norm_num⟩
    (by show (1 : ℤ) * 4 = 2 * 2; norm_num)
  norm_num at this
```

Mathlib の `ℚ` 型はこの商ではありません。これは、分母が正の最下位項で分数を保持する構造であるため、各有理数は 1 つの表現 (F1 の @prop:nq-lowest-terms) を持ちます。このような型の等価性はフィールドの等価性であり、プログラムはそれをテストできます。商は構造が存在することを証明するための適切なツールであり、多くの場合、計算には正規形の方が適しています。

## マルチセット

セクション 8.4 では、`Multiset α` の定義を `Quotient (List.isSetoid α)` として出力しました。関係は `List.Perm` であり、「の順列です」。したがって、マルチセットに対する関数は、順序に依存しないリストに対する関数です。合計は 1 です。

```lean
def F4.msum : Multiset ℕ → ℕ :=
  Quotient.lift (fun l : List ℕ => l.sum) (by
    intro l₁ l₂ h
    exact List.Perm.sum_eq h)

example : F4.msum ([3, 1, 4] : Multiset ℕ) = 8 := rfl
example : ([3, 1, 4] : Multiset ℕ) = [4, 3, 1] := by decide
```

証明 `List.Perm.sum_eq` は、順列によって合計が変化しないことを示しています。最初の例では、リフトがクラスで計算されるため、`rfl` によって計算されます。 2 番目のリストは、Mathlib が 2 つのリストが互いの順列であるかどうかを決定するため、決定可能です。

::: check chk:sfq-quotients
1. `Quotient.sound` と `Quotient.exact` の違いは何ですか?
2. `Quotient.lift (fun a => a)` がマップ `F4.Mod 5 → ℤ` を提供しないのはなぜですか?どのマップ `ℤ → ℤ` が各クラスをリフトしてその要素の 1 つに送信しますか?
3. 分母 `fun p : F4.Frac => p.den` は `F4.Q` で明確に定義されていますか?理由を述べてください。
:::
