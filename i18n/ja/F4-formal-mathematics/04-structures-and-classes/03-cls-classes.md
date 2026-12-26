---
title: 型クラス
---

自然数、整数、実数、ベクトル、行列に対して `a + b` と書きますが、そのたびに加算が別の関数になります。 Lean は、`a` と `b` のタイプから適切なものを選択します。このメカニズムは型クラスです。つまり、Lean が値を独自に見つける構造体です。

## クラスとインスタンス

```lean
namespace F4
class Double (α : Type) where
  double : α → α
instance : Double ℕ where
  double n := 2 * n
instance : Double String where
  double s := s ++ s
#eval Double.double 21
#eval Double.double "ab"
end F4
```

```text
42
"abab"
```

::: definition def:cls-type-class (Type class) {lean="none: a command of Lean that declares a structure"}
**型クラス**は、`structure` の代わりに `class` を使用して宣言された構造体です。そのプロジェクションは、構造体の値を角括弧内に記述されたインスタンス引数として受け取ります。Lean はそれを自動的に埋めます。
:::

::: definition def:cls-instance (Instance) {lean="none: a command of Lean that declares a value"}
クラス `C` の **インスタンス** は、`instance` で宣言された `C α` 型の値です。 Lean はインスタンスをテーブルに保持し、テーブルを検索して各インスタンスの引数を埋めます。
:::

プロジェクション `Double.double` には、角括弧内の引数としてクラス値が含まれます。

```lean
namespace F4
#check @Double.double
def quad {α : Type} [Double α] (a : α) : α := Double.double (Double.double a)
#eval quad 5
end F4
```

```text
@Double.double : {α : Type} → [self : Double α] → α → α
20
```

`quad` などの関数は、インスタンスを持つ各型に対して機能します。引数 `[Double α]` は、呼び出し元がそれを与えず、Lean がそれを見つけることを示します。 `quad 5` の場合、Leanは `α` が `ℕ` であることを認識し、テーブル内で `Double ℕ` の値を探します。何もない場合は、エラーが報告されます。

```text
error: failed to synthesize instance of type class
  Double Float

Hint: Type class instance resolution failures can be inspected with the `set_option trace.Meta.synthInstance true` command.
```

クラスには証明を保持することもできます。 Mathlib のほとんどのクラスは、セクション 4.1 の構造と同様に、演算とそれに関する公理を保持します。構造からの唯一の変更は、Lean が値を見つけることです。

## クラスによる記法

Leanの`+`はクラスの関数の表記です。 `pp.notation false` では Lean がそれを表示し、`pp.explicit true` ではインスタンスを表示します。

```lean
set_option pp.notation false in
#check fun a b : ℕ => a + b
set_option pp.explicit true in
#check fun a b : ℕ => a + b
```

```text
fun a b => HAdd.hAdd a b : Nat → Nat → Nat
fun a b => @HAdd.hAdd Nat Nat Nat (@instHAdd Nat instAddNat) a b : Nat → Nat → Nat
```

@fig:cls-notation は、自然数の加算まで `a + b` に続きます。 `HAdd α β γ` は、`α` と `β` を加算したクラスで、結果は `γ` になります。点とベクトルなどの 2 つのタイプの合計が許可されます。インスタンス `instHAdd` は `Add α` から `HAdd α α α` を作成します。`instAddNat` はコア ライブラリの `Add ℕ` であり、そのフィールドは第 2 章の関数 `Nat.add` です。

::: figure fig:cls-notation {fig=f4-cls-notation width=1.0}
`a + b`から`Nat.add a b`への道。表記すると`HAdd.hAdd a b`となります。インスタンス検索では、`HAdd ℕ ℕ ℕ` の引数に `instHAdd` が入力されますが、これには `Add ℕ` が必要で、テーブルでは `instAddNat` が得られます。インスタンスを展開すると、第 2 章の機能が得られます。
:::

したがって、`Add` のインスタンスによって独自の型に `+` を与えます。セクション 4.1 の要点は次のとおりです。

```lean
namespace F4
structure Point where
  x : ℝ
  y : ℝ
instance : Add Point where
  add p q := ⟨p.x + q.x, p.y + q.y⟩
instance : Zero Point where
  zero := ⟨0, 0⟩
example (p q : Point) : (p + q).x = p.x + q.x := rfl
end F4
```

証明は `rfl` です。`p + q` はインスタンスを通じて匿名コンストラクターに展開され、その射影 `x` は `p.x + q.x` です。

## 数値とデフォルトのインスタンス

数字も表記です。 `(2 : ℝ)` は `OfNat.ofNat 2` で、クラス `OfNat ℝ 2` のインスタンスがあります。

```lean
set_option pp.explicit true in
#check (2 : ℝ)
```

```text
@OfNat.ofNat Real (nat_lit 2) (@instOfNatAtLeastTwo Real (nat_lit 2) Real.instNatCast ⋯) : Real
```

数値のタイプを何も修正しない場合、Lean はデフォルトのインスタンスを使用します。数値のデフォルトは `ℕ` です。

```lean
#check 2
#check 2 + 2
#check fun n => n + 1
#check (1 : ℝ) + 2
```

```text
2 : ℕ
2 + 2 : ℕ
fun n => n + 1 : ℕ → ℕ
1 + 2 : ℝ
```

最後の行では、`1` の型が固定され、`2` は `HAdd` を通じて同じ型を取得します。タイプのない数字は、驚きを引き起こす一般的な原因です。以下のステートメントでは、数値は自然数であり、`ℕ` の減算は `0` で停止するため、ステートメントは true です。

```lean
example : 2 - 3 = 0 := rfl
```

::: check chk:cls-classes
1. `def quad {α : Type} [Double α] (a : α)` では、呼び出し元はどの引数を与え、Leanはどの引数を見つけますか?
2. Lean は `#eval F4.quad (1.5 : Float)` について何を報告しますか?またその理由は何ですか?
3. 他に解決策がない場合、`fun x => x * 3 + 1` の `x` のタイプは何ですか?
:::
