---
title: 階級と基礎
---

各セットはどこかのステージで登場するのでしょうか？ステージは空のセットから構築されるため、無限下降チェーン $x_0 \ni x_1 \ni x_2 \ni \dots$ を持つセットは決して出現できません。基礎の公理 (@def:zfc-foundation) はそのような連鎖を排除しており、このセクションではそれがまさに必要なものであることを示しています。この証拠は、$x$ のメンバーやそのメンバーなどを下から見ていきます。

::: definition def:cum-transitive-closure (推移閉包)
$x$をセットとします。 $n$ の再帰によって $x_0 = x$ と $x_{n+1} = \bigcup x_n$ を定義します。 $x$ の **推移閉包** は、集合 $\operatorname{TC}(x) = \bigcup_{n \in \omega} x_n$ です。
:::

::: lean def:cum-transitive-closure
:::

集合 $x_n$ は第 2 章の漸化定理 (@thm:zrel-recursion) により存在し、和集合は置換と和集合により存在します。したがって、$\operatorname{TC}(x)$ は、$x$ のメンバー、メンバーのメンバーなどを保持します。これは推移的です。$z \in y \in x_n$ の場合は $z \in x_{n+1}$ です。 $x = x_0$ 以降、$x$ が含まれます。それはそのような最小のセットです。 $T$ が推移的で $x \subseteq T$ の場合、帰納法によりそれぞれの $x_n \subseteq T$、つまり $\operatorname{TC}(x) \subseteq T$ になります。推移集合は、それ自体の推移閉包です。 @fig:cum-transitive-closure に例を示します。

::: figure fig:cum-transitive-closure {fig=f3-cum-transitive-closure width=0.85}
$x = \{\{\{\emptyset\}\}, 2\}$ を $2 = \{\emptyset, \{\emptyset\}\}$ とともにツリーとして設定します。推移閉包 $\operatorname{TC}(x)$ は、ルート以下のノードのセットです: $\{\emptyset\}$、$\{\{\emptyset\}\}$、$2$、および $\emptyset$。ルートの下のノードは色付きです。異なる場所にぶら下がっている等しいセットは、$\operatorname{TC}(x)$ の 1 つのメンバーです。
:::

::: theorem thm:cum-foundation-hierarchy (財団が各セットをステージに設置)
ZF の公理によれば、各セットはあるステージ $V_\alpha$ のメンバーです。したがって、$V$ はすべてのセットのクラスです。
:::

::: proof
あるセット $x$ がステージにないとします。 $x \in T$ との推移集合を $T = \operatorname{TC}(\{x\})$ とします。分離すると$Y = \{z \in T : z \text{ is in no stage}\}$がセットとなり、$x \in Y$となります。財団により、$Y$ には $z \cap Y = \emptyset$ を持つメンバー $z$ がいます。 $T$ は推移的であるため、各 $w \in z$ は $T$ 内にあり、$w \notin Y$ になります。したがって、各 $w \in z$ は何らかの段階にあります。 $\alpha_w$ を $\alpha$ と $w \in V_\alpha$ の最小値とします。代替品として$\alpha = \sup\{\alpha_w : w \in z\}$が存在します。次に、$w \in z$ ごとに $w \in V_{\alpha_w} \subseteq V_\alpha$、@prop:cum-stage-transitive で計算します。つまり、$z \subseteq V_\alpha$、および$z \in V_{\alpha + 1}$です。これは $z \in Y$ と矛盾します。
:::

::: lean thm:cum-foundation-hierarchy
:::

最初の段階で各セットが表示され、それによってセットを測定します。

::: definition def:cum-rank (ランク)
セット $x$ の **ランク** ($\operatorname{rank}(x)$ と書きます) は、$x \subseteq V_\alpha$ を持つ最小順序の $\alpha$ です。
:::

::: lean def:cum-rank
:::

最小の $\alpha$ は @thm:cum-foundation-hierarchy によって存在します。$x \in V_\beta$ の場合、$V_\beta$ は推移的であるため、$x \subseteq V_\beta$ になります。 $x \subseteq V_\alpha$ は $x \in V_{\alpha + 1}$ を意味するため、$x$ のランクも $x \in V_{\alpha + 1}$ と最も低い $\alpha$ になります。セクション 10.7 に示すように、Mathlib はこの定義を使用します。たとえば、$\operatorname{rank}(\emptyset) = 0$ や $\operatorname{rank}(\{\emptyset\}) = 1$ などです。 @fig:cum-rank は、小さなセットのランクを示します。

::: figure fig:cum-rank {fig=f3-cum-rank width=0.85}
ランクの高みにあるセットとそのメンバー。線は各セットをそのメンバーに結合します。各セットのランクは、メンバーの最大ランクより 1 つ大きく、最上位のセット $\{3, \{\{\emptyset\}\}\}$ はランク $4$ になります。
:::

::: proposition prop:cum-rank-properties (ランクのプロパティ)
すべてのセット $x$、$y$、および各順序数 $\alpha$:

1. $\operatorname{rank}(x) < \alpha$ のときは $x \in V_\alpha$;だから$V_\alpha = \{x : \operatorname{rank}(x) < \alpha\}$;
2. $y \in x$の場合は$\operatorname{rank}(y) < \operatorname{rank}(x)$。
3. $\operatorname{rank}(x) = \sup\{\operatorname{rank}(y) + 1 : y \in x\}$;
4. $\operatorname{rank}(\alpha) = \alpha$。
:::

::: proof
パート 1. $\operatorname{rank}(x) = \beta < \alpha$ の場合は、$x \in V_{\beta + 1} \subseteq V_\alpha$。逆に、$x \in V_\alpha$ とし、$\beta$ を $x \in V_\beta$ の最小順順序数とします。この場合、$\beta$ は $0$ ではなく、ユニオン $\bigcup_{\gamma < \beta} V_\gamma$ のメンバーが初期段階にあるため、これは制限ではありません。つまり、$\beta = \gamma + 1$、$x \subseteq V_\gamma$、$\operatorname{rank}(x) \le \gamma < \beta \le \alpha$です。

パート 2. $\alpha = \operatorname{rank}(x)$ にしましょう。次に、$y \in x \subseteq V_\alpha$、つまりパート 1 による $\operatorname{rank}(y) < \alpha$。

パート 3. $\alpha$ を最高値とします。パート 2 では、$y \in x$ ごとに $\operatorname{rank}(y) + 1 \le \operatorname{rank}(x)$、つまり $\alpha \le \operatorname{rank}(x)$ になります。逆に、各 $y \in x$ には $\operatorname{rank}(y) < \alpha$ があるため、パート 1 では $y \in V_\alpha$、$x \subseteq V_\alpha$ になります。つまり$\operatorname{rank}(x) \le \alpha$。

パート 4。$\alpha$ およびパート 3、$\operatorname{rank}(\alpha) = \sup\{\beta + 1 : \beta < \alpha\} = \alpha$ の帰納法による。
:::

::: lean prop:cum-rank-properties
:::

パート 4 は、$V$ に各順序数が含まれていることを示しています。したがって、第 3 章の Burali-Forti パラドックスにより、$V$ はセットではありません。パート 3 では、ステージを参照せずに、メンバーのランクからランクを計算します。アッカーマン コードによって与えられる遺伝的に有限な集合の場合、これは短い再帰です。

::: algorithm alg:cum-rank (コード化セットのランク)
1. 入力: 遺伝的に有限な集合のアッカーマン コード $x$
2. $r \gets 0$
3. $x$ に設定されている各ビット $y$ について:
4. | $r \gets \max(r, \operatorname{rank}(y) + 1)$
5. 出力$r$
:::

```go file=examples/F3/hfset/cum.go region=rank
r := 0 // the supremum of the empty set
for _, y := range Members(x) {
    if s := Rank(y) + 1; s > r {
        r = s // rank(x) = sup{rank(y) + 1 : y ∈ x}
    }
}
return r
```

$x$ の各メンバーのコードは $x$ よりも小さいため、再帰は停止します。 $x$ のメンバー $y$ は、$x$ のビット長未満のコードを持ち、帰納的に $\operatorname{rank}(x)$ は最大でも $x$ のビット長になります。テストでは、$65536$ 以下のすべてのコードについてこの境界をチェックします。また、@prop:cum-rank-properties、パート 1 もチェックします。コード $x$ は、$V_{\operatorname{rank}(x)}$ のサブセットであり、それより小さなステージのサブセットです。コード化セットの推移閉包は、メンバーのメンバーを収集する検索から得られます。

::: algorithm alg:cum-transitive-closure (コード化セットの推移閉包)
1. 入力: 遺伝的に有限な集合のコード $x$
2. $t \gets x$; $s \gets$ $x$ のメンバーのリスト
3. $s$ が空ではない場合:
4. | $s$ からコード $y$ を削除します
5. | $y$ と $z \notin t$ の各メンバー $z$:
6. | | $z$ を $t$ と $s$ に追加します
7. 出力$t$
:::

```go file=examples/F3/hfset/cum.go region=closure
tc := x
todo := Members(x)
for len(todo) > 0 {
    y := todo[len(todo)-1]
    todo = todo[:len(todo)-1]
    for _, z := range Members(y) {
        if !In(z, tc) { // z is a member of a member: put it in
            tc |= 1 << z
            todo = append(todo, z)
        }
    }
}
return tc
```

第 4 章では、@alg:tfr-rank との有限の十分に根拠のある関係のランクを計算しました。推移集合上の所属関係はこのような関係であり、その順位がこの節の順位である。テストでは、2 つのプログラムが一致していることを確認します。$4096$ の下の各コード $x$ に対して、@alg:tfr-rank を $\operatorname{TC}(x)$ 上の $\in$ に適用します。

※下地なし※ @thm:cum-foundation-hierarchyの証明のみ下地を使用しております。これがなければ、十分に根拠のある集合のクラス $\mathrm{WF} = \bigcup_\alpha V_\alpha$ は宇宙よりも小さくなる可能性があります。 ZF の各公理は、基礎を含めて $\mathrm{WF}$ に対してのみその量化子を読み取る場合には依然として真です。つまり、基盤のない ZF が一貫しているなら、ZF [@kunen2011] も一貫しています。したがって、財団は矛盾の危険を追加しません。

::: check chk:cum-rank
1. $\{\{\emptyset\}\}$、$\{\emptyset, \{\{\emptyset\}\}\}$、$\omega$ のランクを見つけます。
2. Find $\operatorname{TC}(\{\{\{\emptyset\}\}\})$.
3. $\operatorname{rank}(x) = 5$ の場合、どのステージに $x$ が含まれますか?
:::
