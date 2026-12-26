---
title: 構造ルール
---

ゲンツェンの微積分には、接続詞について言及していない 3 つの規則、*構造規則*がありました。 Exchange は左側の式の順序を変更しますが、LJ の左側はマルチセットであるため、その必要はありません。他の 2 つは弱体化し、縮小しています。
$$ \dfrac{\Gamma \Rightarrow C}{\Gamma, A \Rightarrow C}\ \mathrm{W} \qquad\qquad \dfrac{\Gamma, A, A \Rightarrow C}{\Gamma, A \Rightarrow C}\ \mathrm{C} $$
弱化では使用されていない仮定が追加され、縮小では 1 つの仮定が 2 回使用されます。このセクションでは、LJ がそれらをルールとして必要としないことを示し、その後、この章の残りの部分で取り上げられるルール、つまりカットを追加します。

LJ では、ルールの前提がいつでも結論が導き出せる場合、そのルールは *許容* されます。さらに、高さの前提 $h$ の導出によって高さの結論が最大 $h$ になる場合、*高さの維持は許容されます*。

## 弱体化

::: lemma lem:cutel-weaken (弱体化)
$\Gamma \Rightarrow C$ に高さの導出 $h$ がある場合、$\Gamma, A \Rightarrow C$ には、式 $A$ ごとに高さの導出 $h$ があります。
:::

::: proof
$A$ を導出のすべてのシーケンスの左側に追加します。 LJ の各ルールはあらゆるコンテキストを許可するため、すべてのステップはそのルールのインスタンスのままです。公理 $\Gamma, p \Rightarrow p$ は公理 $\Gamma, A, p \Rightarrow p$ になり、他のすべてのルールでは $A$ が結論と各前提のコンテキストに入ります。木は同じ形なので高さも同じです。
:::

::: lean lem:cutel-weaken
:::

```go file=examples/F7/seq/admissible.go region=cutel-weaken
// Weaken adds a to the left side of every sequent of d: a derivation of Γ ⇒ C becomes one of Γ, a ⇒ C with the
// same height (lem:cutel-weaken).
func Weaken(d *Deriv, a *P) *Deriv {
    return down(d, func(g []*P) []*P { return with(g, a) }, func(p *Deriv) *Deriv { return Weaken(p, a) })
}
```

ヘルパー `down` は、新しい左辺と新しい前提を使用して導出の最後のステップを再構築し、`with` は左辺に数式を追加します。

## 反転

ルールの前提がその結論から導出可能である場合、そのルールは *反転可能* です。 LJ のほとんどのルールはこのようになっており、これにより検索で選択の余地なくルールが適用されます。

::: proposition prop:cutel-inversion (反転)
$h$ を左のシーケンスの導関数の高さとします。右側の各シーケンスには、高さの導出値が最大 $h$ あります。

1. $\Gamma, A \wedge B \Rightarrow C$から、続く$\Gamma, A, B \Rightarrow C$。
2. $\Gamma, A \vee B \Rightarrow C$ からのシーケンスは $\Gamma, A \Rightarrow C$ と $\Gamma, B \Rightarrow C$ です。
3. $\Gamma, A \to B \Rightarrow C$から、続く$\Gamma, B \Rightarrow C$。
4. $\Gamma \Rightarrow A \to B$から、続く$\Gamma, A \Rightarrow B$。
5. $\Gamma \Rightarrow A \wedge B$ からのシーケンスは $\Gamma \Rightarrow A$ と $\Gamma \Rightarrow B$ です。
:::

::: proof
パート 1 を $h$ の帰納法によって証明します。 @exr:cutel-admissible-proof は、証明が同じ種類の他の部分を要求します。 $d$ を高さ $h$ の $\Gamma, A \wedge B \Rightarrow C$ の派生とし、その最後のルールを見てみましょう。

$A \wedge B$ に基づいて動作する $\mathrm{L}{\wedge}$ の場合、その前提は $\Gamma, A, B \Rightarrow C$ であり、高さ $h - 1$ が導出されます。 $\mathrm{Ax}$であれば、$C$は$A \wedge B$ではない左側の原子なので、$C$は$\Gamma$にあり、$\Gamma, A, B \Rightarrow C$も公理です。 $\mathrm{L}{\bot}$ の場合、$\bot$ は $\Gamma$ 内にあり、同じことが当てはまります。他のすべてのケースでは、ルールは右側または $\Gamma$ の式に基づいて機能し、その各前提には左側に $A \wedge B$ があります。その理由は、左側のルールでは主公式のみが削除され、$\mathrm{L}{\to}$ の左側の前提では何も削除されないためです。敷地の高さは $h$ より低いため、帰納法仮説により、それぞれの敷地で $A \wedge B$ が $A, B$ に置き換えられますが、それ以上の高さはなく、同じ規則により、最大 $h$ の高さの $\Gamma, A, B \Rightarrow C$ が得られます。
:::

::: lean prop:cutel-inversion
:::

パート 2 と 3 の関数 `InvOr` と `InvImpL` は、パート 1 の `InvAnd` と同じ形式です。ここでは、パート 4 の `InvAnd` と関数 `InvImpR` を示しますが、これを弱める必要があります。

```go file=examples/F7/seq/admissible.go region=cutel-invert
// InvAnd turns a derivation of Γ, A ∧ B ⇒ C into one of Γ, A, B ⇒ C, no higher (prop:cutel-inversion).
func InvAnd(d *Deriv, ab *P) *Deriv {
    if acts(d, ab) {
        return d.Prem[0]
    }
    edit := func(g []*P) []*P { return with(without(g, ab), ab.A, ab.B) }
    return down(d, edit, func(p *Deriv) *Deriv { return InvAnd(p, ab) })
}

// InvImpR turns a derivation of Γ ⇒ A → B into one of Γ, A ⇒ B. Every premise of a left rule has A → B on the
// right, except the left premise of L→, which gets A by weakening.
func InvImpR(d *Deriv) *Deriv {
    ab := d.Seq.C
    if d.Rule == RImp {
        return d.Prem[0]
    }
    prem := make([]*Deriv, len(d.Prem))
    for i, p := range d.Prem {
        if d.Rule == LImp && i == 0 {
            prem[i] = Weaken(p, ab.A)
        } else {
            prem[i] = InvImpR(p)
        }
    }
    return mk(with(d.Seq.Gamma, ab.A), ab.B, d.Rule, d.Main, prem...)
}
```

関数 `acts` は、最後のルールが指定された式に作用する左ルールかどうかを示します。公理では、`InvAnd` は `down` に陥り、新しい左辺をもつ公理が残ります。これが証明の議論です。

一部のルールがリストにありません。ルール $\mathrm{R}{\vee}_1$ と $\mathrm{R}{\vee}_2$ は反転できません。$p \vee q \Rightarrow p \vee q$ は @lem:cutel-identity によって導出可能ですが、$p \vee q \Rightarrow p$ と $p \vee q \Rightarrow q$ は反転できません。 $\mathrm{L}{\to}$ の左の前提も結論によって決まりません。$p \to q \Rightarrow p \to q$ は導出可能ですが、$p \to q \Rightarrow p$ は導出可能ではありません。 $p \vee q \Rightarrow p$ の場合、公理は適用されず、他の唯一のルールは $\mathrm{L}{\vee}$ であり、その前提 $q \Rightarrow p$ はルールがまったく存在しないという結論になります。 $p \to q \Rightarrow p$ の場合、適用される唯一のルールは $\mathrm{L}{\to}$ であり、その左の前提は再び $p \to q \Rightarrow p$ です。したがって、最小の高さの導出には、同じシーケンスのより低い高さが含まれることになりますが、これは不可能です。検索ではバックトラッキングを使用してこれらのルールを試す必要があり、@sec:cutel-g4ip はこれに基づいて構築されています。

## 収縮

::: theorem thm:cutel-admissible (衰弱と収縮は許容される)
LJ では、身長を維持するために衰弱と収縮は許容されます。高さ $h$ の $\Gamma \Rightarrow C$ を導出すると、高さ $h$ の $\Gamma, A \Rightarrow C$ の 1 つが得られ、高さ $h$ の $\Gamma, A, A \Rightarrow C$ を導出すると、高さ $h$ の $\Gamma, A \Rightarrow C$ の 1 つが得られます。
:::

::: proof
弱体化は@lem:cutel-weaken。縮小には、$h$ の誘導をすべての $\Gamma$、$A$、$C$ に対して一度に使用します。 $d$ から高さ $h$ の $\Gamma, A, A \Rightarrow C$ を導出させます。

$d$ の最後のルールが $A$ のコピーには作用しないとします。次に、@prop:cutel-inversion の証明のように、公理は $A$ のコピーが 1 つ少ない公理のままであり、他のすべてのルールでは、$A$ の両方のコピーが各前提の左側にあります。帰納仮説は各前提から 1 つのコピーを削除し、同じルールにより $\Gamma, A \Rightarrow C$ が与えられます。

最後のルールが $A$ のコピーに作用する場合は、$A$ の形式を調べます。

$A = B \wedge D$ の場合、前提条件は $\Gamma, A, B, D \Rightarrow C$、高さ $h - 1$ です。反転 (@prop:cutel-inversion、パート 1) では高さが最大 ​​$h - 1$ の $\Gamma, B, D, B, D \Rightarrow C$ が得られ、帰納法仮説を 2 回適用すると高さは最大で $h - 1$ の $\Gamma, B, D \Rightarrow C$ が得られ、$\mathrm{L}{\wedge}$ では $\Gamma, A \Rightarrow C$ が得られます。

$A = B \vee D$ の場合、前提条件は $\Gamma, A, B \Rightarrow C$ および $\Gamma, A, D \Rightarrow C$ です。反転 (パート 2) により、最初のものが $\Gamma, B, B \Rightarrow C$ に、2 つ目が $\Gamma, D, D \Rightarrow C$ に変わり、帰納法仮説によってそれらが短縮され、$\mathrm{L}{\vee}$ は $\Gamma, A \Rightarrow C$ になります。

$A = B \to D$ の場合、$\mathrm{L}{\to}$ の左側の前提が両方のコピーと $\Gamma, A, D \Rightarrow C$ を保持するため、前提は $\Gamma, A, A \Rightarrow B$ になります。帰納法仮説により、最初の仮説が $\Gamma, A \Rightarrow B$ に変わります。反転 (パート 3) により 2 番目が $\Gamma, D, D \Rightarrow C$ に、帰納仮説が $\Gamma, D \Rightarrow C$ に変わります。次に、$\mathrm{L}{\to}$ は $\Gamma, A \Rightarrow C$ を与えます。

$A$ がアトムまたは $\bot$ であるケースは、アトムまたは左側の $\bot$ に作用するルールがないため、ここでは発生しません。いずれの場合も、新しい導出の高さは最大 $h$ です。
:::

::: lean thm:cutel-admissible
:::

その証拠はプログラムです。関数 `Contract` はケースバイケースでこれに従います。

```go file=examples/F7/seq/admissible.go region=cutel-contract
// Contract turns a derivation of Γ, A, A ⇒ C into one of Γ, A ⇒ C, no higher (thm:cutel-admissible). If the last
// rule acts on one copy of A, the other copy is taken apart by an inversion, and the parts are contracted.
func Contract(d *Deriv, a *P) *Deriv {
    g, c := without(d.Seq.Gamma, a), d.Seq.C
    if !acts(d, a) {
        return down(d, func(h []*P) []*P { return without(h, a) }, func(p *Deriv) *Deriv { return Contract(p, a) })
    }
    switch a.Kind {
    case cuho.And:
        p := InvAnd(d.Prem[0], a) // Γ', A, B, A, B ⇒ C
        return mk(g, c, LAnd, a, Contract(Contract(p, a.A), a.B))
    case cuho.Or:
        p0 := Contract(InvOr(d.Prem[0], a, 0), a.A)
        p1 := Contract(InvOr(d.Prem[1], a, 1), a.B)
        return mk(g, c, LOr, a, p0, p1)
    }
    p0 := Contract(d.Prem[0], a)               // Γ', A → B ⇒ A
    p1 := Contract(InvImpL(d.Prem[1], a), a.B) // Γ', B ⇒ C
    return mk(g, c, LImp, a, p0, p1)
}
```

## カットルール

::: definition def:cutel-cut (カット)
**カットルール**はルールです
$$ \dfrac{\Gamma \Rightarrow D \qquad \Gamma, D \Rightarrow C}{\Gamma \Rightarrow C}\ \mathrm{Cut} $$
任意のマルチセット $\Gamma$ および式 $D$ および $C$ の場合。式$D$は*カット式*です。カットルールを使用した LJ は、微積分 LJ + カットです。
:::

::: lean def:cutel-cut
:::

切り口は、数学者が補題をどのように使用するかです。$\Gamma$ から $D$ を証明し、次に $D$ と $\Gamma$ を使用して $C$ を証明します。これはシーケンスを読むのに適切であり、派生を短くするルールです。これは、部分式のプロパティを破る唯一のルールでもあります。カットの式 $D$ は結論に現れないため、カットを下から上に読み取る検索では、無限にある式の中からカットを推測する必要があります。 Gentzen の Hauptsatz は、@sec:cutel-hauptsatz で、LJ ではカットルールが許容されると述べています。 @sec:cutel-translation は、最初に、カットが消去からの自然演繹によって行われることを示しています。

::: check chk:cutel-structural
1. @sec:cutel-sequentsの$p \wedge q \Rightarrow q \wedge p$の導出に$r$による弱体化を適用します。何が変わるのでしょうか？
2. $p \to q, p \Rightarrow q$ の導出を見つけて、@prop:cutel-inversion のパート 3 で反転します。どのシークエンスが得られますか？
3. @thm:cutel-admissible の証明には、$\mathrm{L}{\to}$ の左側の前提ではなく、@prop:cutel-inversion のパート 3 が必要なのはなぜですか?
:::
