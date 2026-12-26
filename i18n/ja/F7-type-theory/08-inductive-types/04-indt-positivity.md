---
title: 「徹底的なポジティブさ」
---

@def:indt-recursor のレシピはあらゆる宣言に対してリカーサーを提供しますが、一部の宣言ではリカーサーが正規化を破り、`Prop` では `False` を証明します。問題は、宣言されている型から関数を取り出すコンストラクターです。

::: definition def:indt-positive (厳格な積極性)
宣言される型を $T$ とします。タイプ $A$ は、$T$ が $A$ で発生しない場合、または $k \ge 0$ およびパラメーター $\vec{p}$ を持つ $A = (y_1 : B_1) \to \cdots \to (y_k : B_k) \to T\,\vec{p}\,\vec{\imath}$ ($T$ が $B_j$ にもインデックス $\vec{\imath}$ にも発生しない) 場合、$T$ で **厳密に正**です。 $T$ で各コンストラクターの各引数の型が厳密に正である場合、宣言は厳密に正であり、各コンストラクターは $T$ が発生しないインデックスに適用される $T\,\vec{p}$ を返します。
:::

::: lean def:indt-positive
:::

矢印を符号の変化として読みます。矢印の左側が負、右側が正であるため、$(T \to \mathrm{Bool}) \to \mathrm{Bool}$ の $T$ は再び正になります。厳密な肯定性にはさらに多くのことが求められます。$T$ は引数の最終結果としてのみ発生し、矢印の左側や、`List T` のように別の型の引数の内部には発生しません。 Lean は、第 9 章で説明されている変換によって、そのようなネストされた型を受け入れます。

## 負のコンストラクターを持つ型

`inductive D | lam : (f : D → D) → D` を選択します。`D` は `D → D` の矢印の左側にあります。レシピでは、ケース `(f : D → D) → ((a : D) → motive (f a)) → motive (D.lam f)` と ι ルール $D.\mathrm{rec}\,F\,(\mathrm{lam}\,f) \to F\,f\,(\lambda a.\,D.\mathrm{rec}\,F\,(f\,a))$ が引き続き与えられます。関数 `D → D` は `D` の要素を与え、リカーサーはその関数を返すので、`D` は第 1 章の型なし λ 計算を保持でき、項 Ω が戻ります。

::: theorem thm:indt-negative (ネガティブコンストラクター)
1. 単純に型付けされた計算に、型 $D$、コンストラクター $\mathrm{lam} : (D \to D) \to D$、および @def:indt-recursor のリカーサー $D.\mathrm{rec}$ を、動機 $\lambda \_.\,D \to D$ とともに追加します。次に、正規形を持たないタイプ $D$ の閉じた項があります。
2. Leanのロジックに、コンストラクター `mk : (Bad → False) → Bad` を持つ命題 `Bad` と、各命題 `C` の場合分け `Bad.rec' : ((Bad → False) → C) → Bad → C` を追加します。 `False` は証明を持っています。
:::

::: proof
1. タイプ $(D \to D) \to (D \to D \to D) \to D \to D$ の $F = \lambda f.\,\lambda h.\,f$ とします。これは、動機 $\lambda \_.\,D \to D$ の $\mathrm{lam}$ の場合です。しましょう
$$ \omega = \lambda x.\,D.\mathrm{rec}\,F\,x\,x : D \to D, \qquad \delta = \mathrm{lam}\,\omega : D, \qquad \Omega = \omega\,\delta : D. $$
$H = \lambda y.\,D.\mathrm{rec}\,F\,(\omega\,y)$ を使用すると、この用語は次のように短縮されます。
$$ \omega\,\delta \to_\beta D.\mathrm{rec}\,F\,\delta\,\delta \to_\iota F\,\omega\,H\,\delta \to_\beta (\lambda h.\,\omega)\,H\,\delta \to_\beta \omega\,\delta. $$
$H$ 内のリデックスは $\omega\,y$ で、これにより $H' = \lambda y.\,D.\mathrm{rec}\,F\,(D.\mathrm{rec}\,F\,y\,y)$ が得られます。$y$ は変数であるため、$H'$ にはリデックスがありません。 $\omega$、$F$、および $\delta$ という用語には索引がありません。したがって、$H$ の代わりに $H$ または $H'$ を配置したサイクルの 4 つの項のセットは、どの場所でも 1 ステップのリダクションで閉じられます。セット内の各用語の先頭には redex があるため、どれも正常ではありません。 $\Omega$ のすべてのリダクトはセット内にあるため、$\Omega$ には標準形式がありません。
2. `notBad : Bad → False` を `fun b => Bad.rec' (fun f => f b) b` とし、`C := False` とします。ケースは `f : Bad → False` を受け取り、それを `b` に適用します。続いて`notBad (Bad.mk notBad) : False`。
:::

::: lean thm:indt-negative
:::

$F$ は帰納法仮説を削除するため、両方の部分でケース分析のみが使用されます。そのため、問題はリカーサーの強度ではなくコンストラクターにあります。 @fig:indt-negative はサイクルを描きます。$\delta$ は関数 $\omega$ を保持し、$\delta$ に適用される $\omega$ は再び $\delta$ を展開します。

::: figure fig:indt-negative {fig=f7-indt-negative width=1.0}
負のコンストラクター $\mathrm{lam} : (D \to D) \to D$ から構築された用語。 1 つの ι ステップと 3 つの β ステップによって $D.\mathrm{rec}\,F\,\delta\,\delta$ が元に戻るため、この項は正規形に到達することはありません。
:::

Lean は両方の宣言を拒否し、エラー `(kernel) arg #1 of 'D.lam' has a non positive occurrence of the datatypes being declared` が発生し、`Bad.mk` についても同様です。パート 2 では、宣言の代わりに公理のみを使用します。

```lean
axiom Bad : Prop
axiom Bad.mk : (Bad → False) → Bad
axiom Bad.rec' {C : Prop} : ((Bad → False) → C) → Bad → C
theorem notBad : Bad → False := fun b => Bad.rec' (fun f => f b) b
theorem oops : False := notBad (Bad.mk notBad)
#print axioms oops
```

最後の行には `[Bad, Bad.mk, Bad.rec']` がリストされています。これは、宣言によって黙って追加される 3 つの公理です。

## ポジティブだが厳密にはポジティブではない

`mk : ((P → Bool) → Bool) → P` を含むタイプ `P` には、正の位置に `P` があり、Leanは同じメッセージでそれを拒否します。システム F では、正であるが厳密には正ではない帰納型により、項は [@mendler1991] を強く正規化します。命令的 `Prop` では、そのような型は一貫性を壊します。Coquand と Paulin は、型 $((A \to \mathrm{Prop}) \to \mathrm{Prop}) \to A$ のコンストラクターが、構築の微積分 [@coquand1990] で `False` の証明を与えることを示しました。その理由は、$A \to \mathrm{Prop}$ から $A$ への $X \mapsto \mathrm{mk}\,(\lambda p.\,p = X)$ は 1 対 1 であり、カントールの議論が当てはまります。 Lean、Coq、Agda はすべて、厳密なポジティブ性を要求します。

## 小切手

チェックは@def:indt-positiveに続きます。各引数の型をバインダーとその結果に分割し、バインダー内の $T$ を拒否し、結果がパラメーターに適用される $T$ になるように要求します。ヘルパー `self` は最後の部分をチェックします。

```go file=examples/F7/indt/positive.go region=indt-positivity
// Positive checks that d is strictly positive. The error names the first
// bad occurrence.
func Positive(d *Decl) error {
    for _, c := range d.Ctors {
        args, res := d.Args(c)
        if err := d.self(res); err != nil {
            return fmt.Errorf("%s.%s returns %s: %v", d.Name, c.Name, res, err)
        }
        for i, a := range args {
            if err := d.strict(a.Ty); err != nil {
                return fmt.Errorf("%s.%s, argument %d of type %s: %v", d.Name, c.Name, i+1, a.Ty, err)
            }
        }
    }
    return nil
}

// strict accepts a type in which T does not occur, and a type
// (y1 : B1) → ... → (yk : Bk) → T ... in which T occurs in no Bj.
func (d *Decl) strict(a *Ty) error {
    if !Occurs(d.Name, a) {
        return nil
    }
    bs, res := Spine(a)
    for _, b := range bs {
        if Occurs(d.Name, b.Ty) {
            return fmt.Errorf("%s occurs to the left of an arrow, in %s", d.Name, b.Ty)
        }
    }
    return d.self(res)
}
```

拒否する 4 つの宣言に対して小切手が印刷されます。

```text
D.lam, argument 1 of type D → D: D occurs to the left of an arrow, in D
Bad.mk, argument 1 of type Bad → False: Bad occurs to the left of an arrow, in Bad
P.mk, argument 1 of type (P → Bool) → Bool: P occurs to the left of an arrow, in P → Bool
Rose.node, argument 1 of type List Rose: Rose occurs inside an argument of List, in List Rose
```

そして、プログラムの他の 12 個の宣言を受け入れます。 Lean は、そのカーネルが `List` の内部を調べるため、`Rose` を受け入れ、他の 3 つを拒否します。
