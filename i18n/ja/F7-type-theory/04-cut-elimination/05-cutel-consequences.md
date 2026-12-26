---
title: カット除去の結果
---

カットフリーの導出は、公式の一部からではなく、他のものからその目的を構築します。このセクションでは、部分式の性質、論理和の性質との一貫性、決定可能性、およびクレイグの補間定理という 4 つの結果を導き出します。第 3 章では、最初の 3 つを通常の証明用語から証明しました。ここでは、それらはルールの形式から来ています。

## 部分式のプロパティ

::: proposition prop:cutel-subformula (部分式のプロパティ)
LJ の導出におけるすべての式は、その最終シーケンスの式の部分式です。
:::

::: proof
LJ の各ルールでは、前提のすべての式が結論の式の部分式になります。 $\wedge$ および $\vee$ の右側のルールと左側のルールは、式をその部分ごとに置き換えます。 $\mathrm{L}{\to}$ の敷地には、右側に $A$、左側に $B$ があり、どちらも $A \to B$ の一部です。高さに関する帰納法により、導出全体の主張が得られます。
:::

::: lean prop:cutel-subformula
:::

@thm:cutel-hauptsatz では、LJ + Cut で導出可能な順序には、すべての式が最後の順序の部分式となる導関数があります。

## 一貫性と論理和特性

後続の $\Rightarrow \bot$ は、LJ + Cut では導出できません。 @thm:cutel-hauptsatz により、LJ で導出可能になります。しかし、LJ のルールが $\Rightarrow \bot$ で終わることはありません。公理と $\mathrm{L}{\bot}$ には左側に式が必要で、左側のルールには作用する式が必要で、右側のルールには右側に複合式が作成されます。したがって、LJ + Cut は一貫しており、@thm:cutel-translation によって直感的な自然演繹も同様です。

::: proposition prop:cutel-disjunction (Disjunction property) {lean="none: this library has only the case of a derivation without cuts, not the step that removes the cuts"}
LJ + Cut で $\Rightarrow A \vee B$ が導出可能な場合は、$\Rightarrow A$ または $\Rightarrow B$ が導出可能です。
:::

::: proof
@thm:cutel-hauptsatz による LJ の導出を取得します。最後のシーケンスの左側は空であるため、最後のルールは公理、$\mathrm{L}{\bot}$、または左ルールではありません。これは $\vee$ にとって正しいルールであり、その前提は $\Rightarrow A$ または $\Rightarrow B$ です。
:::

証明では最後のルールのみを調べます。すべての正規項の形状が必要な @prop:cuho-disjunction を比較してください。

## 決定可能性

サブ式プロパティは式を制限しますが、左側の式のコピー数は制限しません。また、ルール $\mathrm{L}{\to}$ は主な式を左側の前提に保持します。したがって、@sec:cutel-sequents の検索は永遠に続く可能性があり、@sec:cutel-g4ip はその検索結果を示します。 @sec:cutel-structural の構造規則により、検索する必要がある高さの制限が決まります。

::: proposition prop:cutel-decidable (LJ is decidable) {lean="none: the proof needs the equivalence of G4ip and LJ or the Hauptsatz, which are not yet in Lean"}
シーケンスごとに、それが LJ で導出可能かどうかを決定するアルゴリズムがあります。
:::

::: proof
後続の $S$ を修正し、$\mathrm{Sub}$ をその式の部分式のセットとし、$s$ を $\mathrm{Sub}$ の要素の数とします。 @prop:cutel-subformula により、$S$ の派生における後続のすべての $\Gamma \Rightarrow C$ は、$\mathrm{Sub}$ にその式を持ちます。導出可能なシーケンスの場合、$h^*(\Gamma \Rightarrow C)$ をその導出の最小の高さとします。

値 $h^*(\Gamma \Rightarrow C)$ は、コピー数ではなく、$\Gamma$ と $C$ の一連の式にのみ依存します。実際、$\Gamma$ と $\Gamma'$ が同じ式を持つ場合、縮小では $\Gamma$ がその式のセットに取り込まれ、弱化ではこのセットが $\Gamma'$ に取り込まれ、両方とも高さが維持されます (@lem:cutel-weaken、@thm:cutel-admissible)。

ここで、$h^*(T)$ の帰納法により、導出可能なシーケンス $T$ ごとに導出 $e(T)$ を構築します。最小の高さの $T$ の導出を取得し、最後のルールの各前提 $T'$ の導出を $e(T')$ に置き換えます。 $h^*(T') \leq h^*(T) - 1$ 以降、帰納法により、$e(T)$ の高さは $h^*(T)$ であり、$e(T)$ のすべての分岐に沿って、$h^*$ の値が各ステップで厳密に減少することがわかります。したがって、分岐上の 2 つのシーケンスは $h^*$ の値が異なるため、左側の一連の式または右側の式が異なります。最大で $2^s$ セットと $s$ 右側があるため、ブランチには最大で $s \cdot 2^s$ シーケンスと $h^*(S) \leq s \cdot 2^s$ が含まれます。

したがって、$S$ は、高さの導出が $s \cdot 2^s$ 以下である場合にのみ導出可能です。それぞれのシーケンスは、ルールの有限個のインスタンスの結論であるため、そのような派生も有限個あり、それらすべてを検索することで質問が決まります。
:::

## 補間

$A \to B$ が古典論理のトートロジーで、$A$ と $B$ がいくつかのアトムを共有する場合、共有アトムには式 $I$ が存在し、$A \to I$ と $I \to B$ がトートロジーになります。 $I$ については、「$B$ の外側の $A$ の原子への何らかの代入により、$A$ が真になる」という式を考えます。これは、有限個の選択肢に対して $\vee$ で書かれています。クレイグは、カットフリー微積分 [@craig1957] を使用して述語論理の定理を証明しました。直観的な論理の場合、真理値表は利用できませんが、カットフリー導出により公式が得られます。

::: theorem thm:cutel-interpolation (Craig interpolation) {lean="none: the proof needs the Hauptsatz, which is not yet in Lean"}
$\Gamma_1, \Gamma_2 \Rightarrow C$ を LJ で導出可能とします。次に、$\Gamma_1 \Rightarrow I$ と $\Gamma_2, I \Rightarrow C$ が LJ で導出可能であり、$I$ のすべての原子が $\Gamma_1$ と $\Gamma_2, C$ の両方に出現するような式 $I$ があります。特に、$A \Rightarrow B$ が導出可能な場合、$A \Rightarrow I$ および $I \Rightarrow B$ を導出可能な式 $I$ があり、その原子は $A$ と $B$ の両方に出現します。
:::

式 $I$ は **補間**であり、定理は **クレイグ補間** です。原子がまったくない場合もあります。次に、$\bot$ と式 $\top$ から構築され、これを $\bot \to \bot$ として定義します。後続の $\Gamma \Rightarrow \top$ は、$\mathrm{L}{\bot}$ 上の $\mathrm{R}{\to}$ によって、すべての $\Gamma$ に対して導出可能です。その証拠は前原によるもので、左辺の2パーツを手にカットフリー派生を上がっていく。

::: proof
左側を $\Gamma_1$ と $\Gamma_2$ に分割するすべての方法に対する、$\Gamma_1, \Gamma_2 \Rightarrow C$ の LJ における導出 $d$ の高さの帰納。左辺の式を「その1」または「その2」といいます。それぞれの場合において、$I$ を与え、その原子が正しい場所にあるかどうかのチェックを読者に任せます。これは、前提の補間関数の同じ特性から導き出されます。

*公理* $\Gamma, p \Rightarrow p$。 $p$ がパート 1 にある場合、$I = p$ を取得します。その場合、$\Gamma_1 \Rightarrow p$ と $\Gamma_2, p \Rightarrow p$ は公理です。 $p$ がパート 2 にある場合は、$I = \top$ を取得します。次に、$\Gamma_1 \Rightarrow \top$、$\Gamma_2, \top \Rightarrow p$ が公理になります。ルール $\mathrm{L}{\bot}$ は同じで、$\bot$ がパート 1 にある場合は $I = \bot$、そうでない場合は $I = \top$ になります。

*正しいルール* $\mathrm{R}{\wedge}$ の場合、前提条件は同じ分割で $I_1$ と $I_2$ を与え、$I = I_1 \wedge I_2$: $\mathrm{R}{\wedge}$ によって $\Gamma_1 \Rightarrow I_1 \wedge I_2$ を取得し、$\mathrm{L}{\wedge}$、$\mathrm{R}{\wedge}$ と弱体化によって $\Gamma_2, I_1 \wedge I_2 \Rightarrow A \wedge B$ を取得します。 $\mathrm{R}{\vee}$ については、前提の補間関数を使用します。 $\mathrm{R}{\to}$ の場合、$A$ をパート 2 に置きます。$\Gamma_1 \mid \Gamma_2, A \Rightarrow B$ の内挿 $I$ は、$\mathrm{R}{\to}$ によって $\Gamma_2, I \Rightarrow A \to B$ を与え、$\Gamma_2, A, B$ 内のその原子は $\Gamma_2, A \to B$ にあります。

*$\wedge$ および $\vee$ の左のルール。* 主公式の部分はその部分に移動します。 $\mathrm{L}{\wedge}$ の場合、前提により結論として $I$ が得られます。パート 1 の $A \vee B$ 上の $\mathrm{L}{\vee}$ の場合、前提条件により $I_1$ と $I_2$ および $I = I_1 \vee I_2$ が得られます。$\mathrm{L}{\vee}$ と $\mathrm{R}{\vee}$ によって $\Gamma_1 \Rightarrow I_1 \vee I_2$ が得られ、$\mathrm{L}{\vee}$ によって $\Gamma_2, I_1 \vee I_2 \Rightarrow C$ が得られます。パート2では、$I = I_1 \wedge I_2$。

*パート 2 の $A \to B$ 上の $\mathrm{L}{\to}$。* 左側の前提 $\Gamma, A \to B \Rightarrow A$ は、同じ分割で、$\Gamma_1 \Rightarrow J$ および $\Gamma_2, J \Rightarrow A$ を含む $J$ を与えます。正しい前提 (パート 2 の $B$) では、$K$ と $\Gamma_1 \Rightarrow K$ および $\Gamma_2', B, K \Rightarrow C$ が与えられ、ここで $\Gamma_2 = \Gamma_2', A \to B$ になります。 $I = J \wedge K$ を使用してください。次に、上記の 2 つのシーケンスから $\Gamma_1 \Rightarrow J \wedge K$、$\Gamma_2, J \wedge K \Rightarrow C$ に続いて、$A \to B$ 上の $\mathrm{L}{\wedge}$ と $\mathrm{L}{\to}$ が弱体化します。

*パート 1 の $A \to B$ 上の $\mathrm{L}{\to}$。* ここでは、左側の前提には右側に $A$ があり、$A$ はパート 1 からのものであるため、それを逆に分割します。 $\Gamma_2$ を最初の部分として、$\Gamma_2 \Rightarrow J$ と $\Gamma_1, J \Rightarrow A$ を組み合わせた $J$ が得られます。パート 1 の $B$ を含む正しい前提では、$\Gamma_1', B \Rightarrow K$ および $\Gamma_2, K \Rightarrow C$ を含む $K$ が得られ、ここで $\Gamma_1 = \Gamma_1', A \to B$ になります。 $I = J \to K$ を使用してください。 $\Gamma_1 \Rightarrow J \to K$ の場合は、$\mathrm{R}{\to}$ を適用し、次に $A \to B$ 上の $\mathrm{L}{\to}$ を $\Gamma_1, J \Rightarrow A$ に適用し、さらに $\Gamma_1', J, B \Rightarrow K$ に適用します。 $\Gamma_2, J \to K \Rightarrow C$ の場合、$\mathrm{L}{\to}$ を $J \to K$ から $\Gamma_2, J \to K \Rightarrow J$ (弱体化により $\Gamma_2 \Rightarrow J$ から)、および $\Gamma_2, K \Rightarrow C$ に適用します。 $J$ の原子は $\Gamma_2$ と $\Gamma_1, A$ に存在するため、$\Gamma_1$ に存在し、$K$ の原子は $\Gamma_1$ と $\Gamma_2, C$ に存在します。

最後のクレームでは、$\Gamma_1 = A$ と $\Gamma_2$ を空にします。
:::

関数 `Interpolate` がこの証明です。また、$\top$ および $\bot$ の法則 ($\top \wedge A = A$ など) を使用して単純化するため、補間値は小さくなります。簡略化された式は証明の式と同等であり、新しい原子はありません。これは最後のルールでケースを分割したものです。ここで、`in1` は主公式が $\Gamma_1$ にあることを示し、`sub` と `two` は指定された $\Gamma_1$ の前提条件の内挿をとります。

```go file=examples/F7/seq/interp.go region=cutel-interpolate
switch d.Rule {
case Ax:
    if index(g1, c) >= 0 {
        return c, nil
    }
    return Top(), nil
case LBot:
    if index(g1, cuho.Falsum()) >= 0 {
        return cuho.Falsum(), nil
    }
    return Top(), nil
case RAnd:
    return two(g1, g1, cuho.Cj)
case ROr1, ROr2, RImp:
    return sub(0, g1)
case LAnd:
    if in1 {
        return sub(0, with(without(g1, m), m.A, m.B))
    }
    return sub(0, g1)
case LOr:
    if in1 {
        rest := without(g1, m)
        return two(with(rest, m.A), with(rest, m.B), cuho.Dj)
    }
    return two(g1, g1, cuho.Cj)
case LImp:
    if in1 { // J with Γ2 ⇒ J and Γ1, J ⇒ A; K from the right premise; I = J → K
        return two(g2, with(without(g1, m), m.B), cuho.Im)
    }
    return two(g1, g1, cuho.Cj)
}
```

コマンド `seq -interpolate` は、$\Gamma_1$ と $\Gamma_2$ の間にバーがあるシーケンスを受け取ります。 @sec:cutel-g4ip の証明者で導出を見つけ、それを LJ に変換し、カットを削除し、内挿を読み取って、`interpolant:` の後に出力します。 6 つの例:

|入力 |補間 |
|---|---|
| `p ∧ q \| q → r ⇒ r ∨ s` | `q` |
| `p → q, p \| q → r ⇒ r` | `q` |
| `p ∨ q, ¬p \| q → r ⇒ r` | `q` |
| `p \| p → q ∧ r ⇒ q` | `p` |
| `s ∧ (p ∨ q) \| (p → r) ∧ (q → r) ⇒ r ∨ t` | `p ∨ q` |
| `p → q \| (p → q) → r ⇒ r` | `p → q` |

3 行目では、$p \vee q$ と $\neg p$ を組み合わせると $q$ が得られ、正しい部分に必要なのは $q$ だけです。 5 番目では、原子 $s$ はパート 1 にのみ、$t$ は右側にのみあり、どちらも補間関数にはありません。最後の行では、$\mathrm{L}{\to}$ の両方のケースが使用されています。パート 2 の $(p \to q) \to r$ に関するルールは、右側の前提にパート 2 に $r$ があるため、$I = J \wedge K$ と $K = \top$ を与えます。左側の前提では、$\mathrm{R}{\to}$ はパート 2 に $p$ を置き、パート 1 の $p \to q$ のルールは含意 $J = p \to q$ を与えます。プログラムは、$(p \to q) \wedge \top$ を $p \to q$ として書き込みます。

::: check chk:cutel-consequences
1. $\Rightarrow p \vee q$ のカットフリー派生が存在しないのはなぜですか? @prop:cutel-disjunctionの証明を使用してください。
2. 補間関数として $p \wedge q \mid \;\Rightarrow q \vee r$ を与えます。
3. @prop:cutel-decidable の証明で、後続の $\Rightarrow p \to p$ の $s$ は何ですか? また、高さの限界は何ですか?
:::
