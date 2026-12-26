---
title: 構造物
---

平面の点は 2 つの実数です。分数は整数であり、自然数であり、自然数がゼロではないことの証明です。 Lean では、これらはそれぞれ構造体です。つまり、1 つのコンストラクターを持つ帰納型であり、その引数には名前が付いています。

## フィールド、コンストラクター、プロジェクション

```lean
namespace F4
structure Point where
  x : ℝ
  y : ℝ
#check Point.mk
#check Point.x
end F4
```

```text
F4.Point.mk (x y : ℝ) : Point
F4.Point.x (self : Point) : ℝ
```

::: definition def:cls-structure (Structure) {lean="none: a command of Lean that declares an inductive type"}
**構造体**は、コンストラクターが 1 つある帰納型です。コンストラクターの引数は構造体のフィールドであり、各フィールドには名前と型があります。 Lean はフィールドごとに射影、つまり構造からフィールドの型への関数を定義します。
:::

Lean は、コンストラクター `F4.Point.mk` と、フィールドごとに 1 つのプロジェクション (`F4.Point.x` および `F4.Point.y`) を作成します。ポイントを記述するには、コンストラクターを使用する方法、山括弧を使用する方法、またはフィールドの名前を使用する方法の 3 つがあります。ドット表記では、`p.x` は `Point.x p` となります。

```lean
namespace F4
def p₀ : Point := Point.mk 1 2
def p₁ : Point := ⟨3, -1⟩
def p₂ : Point := { x := 0, y := 5 }
example : p₀.x = 1 := rfl
example (p : Point) : p = ⟨p.x, p.y⟩ := rfl
end F4
```

最後の行は `rfl` で保持されます。点は、その射影が返す点と同じです。これは構造のイータ規則であり、カーネルはそれを定義上の同等性として使用します。属性 `@[ext]` を使用すると、Leanはフィールドが等しい 2 つの構造が等しいことも証明し、戦術 `ext` はこの補題を使用します。

```lean
namespace F4
@[ext] structure Vec2 where
  x : ℝ
  y : ℝ
#check Vec2.ext
end F4
```

```text
F4.Vec2.ext {x y : Vec2} : x.x = y.x → x.y = y.y → x = y
```

## フィールドでの証明

フィールドは `Prop` のタイプを持つことができます。この場合、構造体の各値には証明があり、証明なしでは値を構築できません。

```lean
namespace F4
structure Frac where
  num : ℤ
  den : ℕ
  den_pos : 0 < den
#print Frac
def half : Frac := ⟨1, 2, by norm_num⟩
end F4
```

```text
structure F4.Frac : Type
number of parameters: 0
fields:
  F4.Frac.num : ℤ
  F4.Frac.den : ℕ
  F4.Frac.den_pos : 0 < self.den
constructor:
  F4.Frac.mk (num : ℤ) (den : ℕ) (den_pos : 0 < den) : Frac
```

3 番目のフィールドのタイプは 2 番目のフィールドによって異なります。`self.den` は値自体のフィールド `den` です。したがって、第 2 章のように、構造体は名前を持つ依存ペアです。 @fig:cls-structure-box は、Leanの有理数の横に `F4.Frac` を描画します。その `#print Rat` は、2 つのデータ フィールドと 2 つの証明を示します。

```text
structure Rat : Type
number of parameters: 0
fields:
  Rat.num : ℤ
  Rat.den : ℕ :=
    1
  Rat.den_nz : self.den ≠ 0 := by
    decide
  Rat.reduced : self.num.natAbs.Coprime self.den := by
    decide
constructor:
  Rat.mk' (num : ℤ) (den : ℕ) (den_nz : den ≠ 0 := by decide) (reduced : num.natAbs.Coprime den := by decide) : ℚ
```

::: figure fig:cls-structure-box {fig=f4-cls-structure-box width=0.85}
フィールドのボックスとしての 2 つの構造。データはラインの上にあり、プルーフはラインの下にあります。 `Rat` では、フィールド `den` のデフォルト値は `1` で、2 つの証明にはデフォルトの `by decide` があり、これらを省略すると Lean が実行されます。
:::

`Rat` の値は最下位項では分数であるため、2 つの等しい有理数は等しいフィールドを持ちます。これが、Mathlib が証明 `reduced` を構造体に入れる理由です。つまり、有理数の等しいかどうかはフィールドの等しいことであり、プログラムはそれをテストできます。 Lean はコンパイル時に命題の項を消去するため、実行時に証明にスペースが必要ありません。

## 構造の拡張

構造は別の構造を拡張できます。親のフィールドを取得し、Lean が親に投影を追加します。

```lean
namespace F4
structure Point3 extends Point where
  z : ℝ
def q : Point3 := { x := 1, y := 2, z := 3 }
#check q.x
#check q.toPoint
end F4
```

```text
q.x : ℝ
q.toPoint : Point
```

構造体は、フィールドを共有する 2 つの親を拡張できます。その後、フィールドが 1 回表示されます。 @fig:cls-extends は、Mathlib が最初に出会うケースを示しています。モノイドは結合乗算を備えた半群であり、同じ乗算の単位を持っています。

```lean
namespace F4
structure Semigroup' (α : Type) where
  mul : α → α → α
  mul_assoc : ∀ a b c, mul (mul a b) c = mul a (mul b c)
structure Unital' (α : Type) where
  mul : α → α → α
  one : α
  one_mul : ∀ a, mul one a = a
  mul_one : ∀ a, mul a one = a
structure Monoid' (α : Type) extends Semigroup' α, Unital' α
#print Monoid'
end F4
```

```text
structure F4.Monoid' (α : Type) : Type
number of parameters: 1
parents:
  F4.Monoid'.toSemigroup' : Semigroup' α
  F4.Monoid'.toUnital' : Unital' α
fields:
  F4.Semigroup'.mul : α → α → α
  F4.Semigroup'.mul_assoc : ∀ (a b c : α), self.mul (self.mul a b) c = self.mul a (self.mul b c)
  F4.Unital'.one : α
  F4.Unital'.one_mul : ∀ (a : α), self.mul self.one a = a
  F4.Unital'.mul_one : ∀ (a : α), self.mul a self.one = a
constructor:
  F4.Monoid'.mk {α : Type} (toSemigroup' : Semigroup' α) (one : α) (one_mul : ∀ (a : α), toSemigroup'.mul one a = a)
    (mul_one : ∀ (a : α), toSemigroup'.mul a one = a) : Monoid' α
field notation resolution order:
  F4.Monoid', F4.Semigroup', F4.Unital'
```

::: figure fig:cls-extends {fig=f4-cls-extends width=0.9}
`Monoid'` は `Semigroup'` および `Unital'` を拡張します。フィールド `mul` は両方の親にあり、`Monoid'` に 1 回表示されます。コンストラクターは、`Semigroup'` 全体と、そこに含まれない `Unital'` のフィールドを受け取ります。
:::

二人の親は同じように扱われていません。最初の親はコンストラクターのフィールドであるため、`toSemigroup'` は射影です。 2 番目の親は最初の親と重なるため、Lean は他のフィールドを保存し、それらから `Unital'` を構築する関数として `toUnital'` を定義します。証明 `one_mul` と `mul_one` は、最初の親の `mul` について語っています。これはセクション 4.4 で重要であり、1 つの構造への 2 つのパスは同じ値を与える必要があります。

::: check chk:cls-structures
1. `F4.Point` の点 $(2, 3)$ をこのセクションの 3 つの方法で記述します。
2. なぜ `example : (⟨1, 2⟩ : F4.Point).y = 2 := rfl` が成り立つのでしょうか?
3. `den := 0` で `F4.Frac` の値を構築できますか?何があなたを止めますか？
:::
