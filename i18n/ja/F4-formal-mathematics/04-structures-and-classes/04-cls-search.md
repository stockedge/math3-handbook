---
title: インスタンスの検索
---

角括弧内の引数が欠落している場合、Lean はそれを探します。このセクションでは、その外観と何が問題になる可能性があるかを説明します。コマンド `#synth` は検索を実行し、見つかった値を出力します。

```lean
#synth Add ℕ
#synth Add ℝ
#synth Field ℚ
#synth Module ℝ (Fin 3 → ℝ)
#synth Ring (Matrix (Fin 2) (Fin 2) ℝ)
```

```text
instAddNat
Real.instAdd
Rat.instField
Pi.Function.module (Fin 3) ℝ ℝ
Matrix.instRing
```

最初の 3 つはテーブル内のインスタンスで、それぞれが 1 つの型に対して宣言されています。 4 番目はそうではありません。`Fin 3 → ℝ` のインスタンスが宣言されていません。 Lean は、値のモジュールから関数のモジュールを作成する、引数付きのインスタンス `Pi.Function.module` からそれを構築しました。 `inferInstance` という用語は、`(inferInstance : Add ℕ)` と同様に、用語内で同じ検索を実行します。

## 検索

インスタンスは独自のインスタンス引数を持つことができます。 `Pi.Function.module` は、`Semiring R`、`AddCommMonoid M`、`Module R M` を取得すると、`R`、`I`、`M` ごとに `Module R (I → M)` を与えます。したがって、インスタンスはルールです。そのタイプは、インスタンスが何を提供し、何を必要とするかを示し、**インスタンス検索**はそのようなルールを連鎖させます。

::: definition def:cls-instance-search (Instance search) {lean="none: a procedure of the elaborator, not a declaration"}
クラス目標 $G$ のインスタンスを見つけるために、Lean は、結果が $G$ と等しくなるインスタンスを、最後に宣言されたものから最初に優先順位を付けて試行します。インスタンス引数を持つインスタンスの場合、各引数を順番に検索します。いずれかにインスタンスがない場合、Lean は戻って $G$ の次のインスタンスを試行します。 Lean は、各目標が一度解決されるように、解決した目標と開始した目標のテーブルを保持します。
:::

オプション `trace.Meta.synthInstance` は検索を表示します。 `Add ℕ` の場合は短いです:

```lean
set_option trace.Meta.synthInstance true in
#synth Add ℕ
```

```text
instAddNat
[Meta.synthInstance] ✅️ Add ℕ
  [Meta.synthInstance] ✅️ new goal Add ℕ
    [Meta.synthInstance.instances] #[@AddZero.toAdd, @Lean.Grind.AddCommMonoid.toAdd, @Lean.Grind.Semiring.toAdd, @AddSemigroup.toAdd, @AddCommMagma.toAdd, @Distrib.toAdd, instAddNat]
  [Meta.synthInstance.apply] ✅️ apply instAddNat to Add ℕ
    [Meta.synthInstance.tryResolve] ✅️ Add ℕ ≟ Add ℕ
    [Meta.synthInstance.answer] ✅️ Add ℕ
  [Meta.synthInstance] result instAddNat
```

7 つのインスタンスで `Add ℕ` を与えることができます。そのうち 6 つは、`AddSemigroup.toAdd` などのより大きなクラスからの投影であり、それぞれがより大きなクラスのインスタンスの検索を開始します。 Lean はリストを最後から試すため、`instAddNat` が最初になり、何も必要ありません。より難しい目標の場合、トレースは数百行に及びます。

目標のテーブルは、Lean 4 がこの検索 [@selsam2020] に加えた変更です。これがないと、多くのパスが到達するゴールが各パスで再度解決され、インスタンスのサイクル (互いに与え合う 2 つのクラスなど) によって検索ループが作成されます。

`examples/F4/instances` のプログラムは、ルールの小さなテーブルに対してこの検索を実行します。用語は引数を含む先頭であり、`?` で始まる先頭はルールの変数です。

::: algorithm alg:cls-instance-search (インスタンスの検索)
1. 目標 $G$ が解決された目標のテーブルにある場合、それを返します
2. 各ルール $r$ の順序:
3. | $r$ の先頭を $G$ と一致させます。一致しない場合は、次のルールに進みます
4. | $r$ が必要とする各ゴールについて、試合の変数を入力して、この手順で検索します
5. |各検索が成功した場合は、テーブルに $G$ を入力し、その目標の導出を含む $r$ を返します。
6. $G$ にインスタンスがないことを報告します
:::

テストのルールは、Mathlib 形式の名前が付いたおもちゃのテーブルです。

```go file=examples/F4/instances/instances_test.go region=table
var table = []Rule{
    {"Real.instField", C("Field", real), nil},
    {"Rat.instField", C("Field", rat), nil},
    {"Int.instCommRing", C("CommRing", ints), nil},
    {"Field.toCommRing", C("CommRing", r), []*Term{C("Field", r)}},
    {"CommRing.toRing", C("Ring", r), []*Term{C("CommRing", r)}},
    {"Nat.instCommSemiring", C("CommSemiring", nat), nil},
    {"Ring.toSemiring", C("Semiring", r), []*Term{C("Ring", r)}},
    {"CommSemiring.toSemiring", C("Semiring", r), []*Term{C("CommSemiring", r)}},
    {"Ring.toAddCommGroup", C("AddCommGroup", r), []*Term{C("Ring", r)}},
    {"AddCommGroup.toAddCommMonoid", C("AddCommMonoid", m), []*Term{C("AddCommGroup", m)}},
    {"Semiring.toAddCommMonoid", C("AddCommMonoid", r), []*Term{C("Semiring", r)}},
    {"Semiring.toModule", C("Module", r, r), []*Term{C("Semiring", r)}},
    {"Pi.module", C("Module", r, Arrow(V("I"), m)),
        []*Term{C("Semiring", r), C("AddCommMonoid", m), C("Module", r, m)}},
}
```

検索自体はルールに対するループであり、ルールが必要とする各目標に対して再帰呼び出しが行われます。

```go file=examples/F4/instances/instances.go region=search
// Search finds a derivation of goal, or returns false when none exists.
func (s *Searcher) Search(goal *Term) (*Node, bool) {
    if s.solved == nil {
        s.solved = map[string]bool{}
    }
    return s.search(goal, 0)
}

func (s *Searcher) search(goal *Term, depth int) (*Node, bool) {
    if s.solved[goal.String()] {
        return &Node{Goal: goal, Again: true}, true
    }
    if depth > MaxDepth {
        return nil, false
    }
    for _, r := range s.Rules {
        sub := map[string]*Term{}
        if !match(r.Head, goal, sub) {
            continue
        }
        s.Tried++
        node := &Node{Goal: goal, Rule: r.Name}
        ok := true
        for _, need := range r.Needs {
            kid, found := s.search(subst(need, sub), depth+1)
            if !found {
                ok = false
                break
            }
            node.Kids = append(node.Kids, kid)
        }
        if ok {
            s.solved[goal.String()] = true
            return node, true
        }
    }
    return nil, false
}
```

関数モジュールの目的として、@fig:cls-instance-chain のツリーを出力します。

```go file=examples/F4/instances/instances_test.go region=run
s := &Searcher{Rules: table}
node, ok := s.Search(C("Module", real, Arrow(fin3, real)))
if ok {
    node.Print(os.Stdout)
}
```

```text
Module ℝ (Fin 3 → ℝ)  by Pi.module
  Semiring ℝ  by Ring.toSemiring
    Ring ℝ  by CommRing.toRing
      CommRing ℝ  by Field.toCommRing
        Field ℝ  by Real.instField
  AddCommMonoid ℝ  by AddCommGroup.toAddCommMonoid
    AddCommGroup ℝ  by Ring.toAddCommGroup
      Ring ℝ  (found before)
  Module ℝ ℝ  by Semiring.toModule
    Semiring ℝ  (found before)
```

::: figure fig:cls-instance-chain {fig=f4-cls-instance-chain width=1.0}
おもちゃテーブルの `Module ℝ (Fin 3 → ℝ)` の派生。各ボックスは目標であり、それを解決するルールが記載されています。ライトボックス内の 2 つの目標は以前に解決されており、解決された目標の表にはそれらが一度に表示されます。 Lean 自身の検索では、間にさらに多くのクラスがあり、同様の方法で `Pi.Function.module (Fin 3) ℝ ℝ` が見つかります。
:::

`AddCommMonoid ℕ` の場合、最初のルールはグループを要求しますが、自然数はグループではありません。検索はそのパスを `Field ℕ` までたどりますが、失敗して戻ります。

```go file=examples/F4/instances/instances_test.go region=backtrack
s := &Searcher{Rules: table}
node, _ := s.Search(C("AddCommMonoid", nat))
node.Print(os.Stdout)
fmt.Println("rules tried:", s.Tried)
```

```text
AddCommMonoid ℕ  by Semiring.toAddCommMonoid
  Semiring ℕ  by CommSemiring.toSemiring
    CommSemiring ℕ  by Nat.instCommSemiring
rules tried: 10
```

3 つのステップの導出のための 10 のルール。途中で、検索では `Ring ℕ` を 2 回試行し、1 回はグループの下、もう 1 回はセミリングの下を試みました。失敗したゴールの表があれば、2 回目のトライを省くことができます。 @exr:cls-search-fails は 1 つ追加します。

## ダイヤモンド

@fig:cls-instance-chain では、ゴール `AddCommMonoid ℝ` には 2 つの派生があります。1 つは検索に使用されたグループによるもの、もう 1 つはセミリングによるものです。 2 つのパスがダイヤモンドを形成します。 Mathlib にはひし形がたくさんあり、@fig:cls-diamond は整数のひし形を示します。

::: figure fig:cls-diamond {fig=f4-cls-diamond width=0.85}
ダイヤモンド。 `ℤ` の環構造から、加法基を経由するものと半環を経由する 2 つの射影経路が `AddCommMonoid ℤ` につながります。 2 つの値は `rfl` によって等しいため、各補題ではどちらかを使用できます。
:::

2 つのパスは同じ値、またはそれ以上の値を、定義上の等価性まで同じ値を与える必要があります。可換モノイドに関する補題が群からのインスタンスで記述され、ゴールが半環からのインスタンスを持つとします。補助定理を適用するには、Leanは 2 つのインスタンスを統合する必要があります。それらが等しいことが証明されただけの場合、統合は失敗し、型が一致しないというエラーが表示され、2 つの用語が同じを出力します。 Mathlib では、2 つのパスは `rfl` によって一致します。

```lean
example : @AddCommGroup.toAddCommMonoid ℤ _ = @NonUnitalNonAssocSemiring.toAddCommMonoid ℤ _ := rfl
example : (AddCommGroup.toIntModule ℤ) = Semiring.toModule := by rfl
```

2 行目はモジュールのひし形です。各加法グループは、$n \cdot x = x + \dots + x$ を含む `ℤ` 上のモジュールであり、各リングはそれ自体上のモジュールです。リング `ℤ` の場合は両方が適用され、2 つのスカラー乗算は `rfl` で一致します。これは事故ではありません。クラス `AddMonoid` には、複数の $n \cdot x$ 用のフィールド `nsmul` があり、`ℤ` のインスタンスはそこに `ℤ` の乗算を入れることができます。その後、グループのモジュールとリングのモジュールは同じ機能を使用します。この設計は忘れられた継承 [@affeldt2020] と呼ばれ、@exr:cls-forgetful はなぜそれが必要なのかを尋ねます。

::: check chk:cls-search
1. おもちゃテーブルで `#synth Module ℝ (Fin 3 → ℝ)` はどのインスタンスを使用しますか?検索で使用された順序でルールを指定します。
2. `AddCommMonoid ℕ` の検索で `Ring ℕ` が 2 回試行されるのはなぜですか?
3. `Add T` の 2 つのインスタンスは証明によっては等価ですが、`rfl` によっては等価ではありません。何が間違っているのでしょうか?
:::
