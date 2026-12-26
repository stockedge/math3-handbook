---
title: 演習
---

これらの演習では、特に何も言われなければ、$\kappa$ は測定可能な基数です。 $U$ が $\kappa$ 上の非プリンシパル $\kappa$ 完全ウルトラフィルターである場合、$j : \mathbf{V} \to M$ はセクション 10.5 からの埋め込みです。

::: exercise exr:msbl-principal {level=1}
$S$ をセットとし、$a \in S$ とします。主限外フィルター $U = \{A \subseteq S : a \in A\}$ が各無限基数 $\mu$ に対して $\mu$ 完全であることを示します。逆も示します。各無限基数 $\mu$ に対して $\mu$ 完全である $S$ 上のウルトラフィルターが主要です。
:::

::: exercise exr:msbl-small-unions {level=1}
$\mu$ を無限基数とし、$U$ を $S$ のウルトラフィルターとします。 $\mu$ 未満のメジャー セット $0$ の各和集合がメジャー $0$ を持つ場合に限り、$U$ が $\mu$ 完全であることを示します。次に、$U$ が $\mu$ 完全で、$S$ が $\mu$ よりも少ない部分に分割されている場合、ちょうど 1 つの部分が大きいことを示します。
:::

::: exercise exr:msbl-omega {level=1}
$\omega$ が「数えられない」という単語を除いて可測基数の定義を満たしていることを示します。 @thm:msbl-inaccessible の証明の 2 つの部分のうち、$\omega$ に当てはまるのはどれですか?大規模なセット上の $f(n) < n$ の各関数が大規模なセット上で一定となるような、$\omega$ に非主限外フィルターはありますか?
:::

::: exercise exr:msbl-not-moved {level=1}
$f : \kappa \to \omega_5$ を関数としましょう。一部の $\beta < \omega_5$ に対して $[f] = \beta$ を表示します。 $j(\omega)$、$j(\omega_5)$、$j(\{3, \omega\})$とは何ですか?各 $\alpha < \kappa$ の $j(\kappa + \alpha) = j(\kappa) + \alpha$ を表示します。
:::

::: exercise exr:msbl-small-sets {level=2}
$U$ を、セット $S$ 上の非プリンシパル $\kappa$ 完全限外フィルターとする。 $A \subseteq S$ と $|A| < \kappa$ の各セットが $0$ を測定することを示します。したがって、$|S| = \kappa$ の場合、各大きなセットには $\kappa$ 要素があります。 $\kappa$ 要素のみを含む大規模なセットを使用して、$S = \kappa^+$ 上でそのような $U$ を見つけます。
:::

::: exercise exr:msbl-club {level=2}
$U$ を $\kappa$ 上の通常のウルトラフィルターとし、$C \subseteq \kappa$ をクラブとします。最初に関数 $\xi \mapsto \sup(C \cap \xi)$ を使用して、次に $j(C)$ を使用して、$C \in U$ を表示します。
:::

::: exercise exr:msbl-regular-cardinals {level=2}
$U$ を $\kappa$ の通常の限外フィルターとします。セクション 10.3 のメソッドを使用して、$\{\alpha < \kappa : \alpha \text{ is a regular cardinal}\} \in U$ を示します。大きなセットで $\operatorname{cf} \alpha < \alpha$ があるとします。このような $\alpha$ のそれぞれで余終関数を選択し、$\operatorname{cf}$ に対して正規性を 1 回使用し、次に余終関数の各場所に対して 1 回正規性を使用します。
:::

::: exercise exr:msbl-gch {level=2}
無限基数 $\alpha < \kappa$ ごとに $2^\alpha = \alpha^+$ があるとします。 $2^\kappa = \kappa^+$ を表示します。この方程式が 1 つの通常の限外フィルターのセットで真であれば十分です。
:::

::: exercise exr:msbl-v-kappa {level=2}
$U$ を $\kappa$ 上の非プリンシパル $\kappa$ 完全限外フィルターとします。 $V_{\kappa + 1} \subseteq M$ と $V_{\kappa + 2} \not\subseteq M$ を表示します。
:::

::: exercise exr:msbl-principal-ult {level=2}
$U$ を、点 $a$ を含むセットの $S$ の主限外フィルターとします。 $\operatorname{Ult}(\mathbf{V}, U)$ の崩壊により $[f]$ が $f(a)$ に送信されることを示します。つまり、$M = \mathbf{V}$と$j$が正体です。
:::

::: exercise exr:msbl-limits {level=2}
$\alpha$ がアクセスできない基数の制限であるような、アクセスできない基数 $\alpha < \kappa$ が $\kappa$ あることを示します。次に、この新しい種類の枢機卿のアクセスできない限界についても同じことを示します。
:::

::: exercise exr:msbl-tree-property {level=2}
$T$ を、各レベルが空ではなく、$\kappa$ 未満のノードを持つような高さ $\kappa$ のツリーとする。 $T$ に各レベルを満たすブランチがあることを示します。したがって、アロンザインが $\omega_1$ (@thm:gchl-aronszajn) で見つけた種類の木は $\kappa$ にはありません。
:::

::: exercise exr:msbl-iterate {level=3}
$U$ を $\kappa$ 上の非プリンシパル $\kappa$ 完全限外フィルターとします。

1. $M$ において、集合 $j(U)$ が $j(\kappa)$ 上の非主 $j(\kappa)$ 完全限外フィルターであることを示します。 $k : M \to N$ を、$M$ が $j(U)$ から定義する埋め込みとします。その臨界点は何でしょうか?
2. 各セット $x$ の $k(j(x)) = j(j(x))$ と、制限 $j \restriction M$ が $M$ の $N$ への基本的な埋め込みであることを示します。したがって、$k$ と $j \restriction M$ は、すべてのセット $j(x)$ に一致する、$M$ の $N$ への 2 つの埋め込みです。それらが違うことを示してください。
3. $U^2$ を、$\{\alpha : \{\beta : (\alpha, \beta) \in X\} \in U\} \in U$ を持つすべての $X \subseteq \kappa \times \kappa$ のファミリーとします。 $U^2$ が非プリンシパル $\kappa$ 完全限外フィルターであり、その埋め込みが $k \circ j : \mathbf{V} \to N$ であることを示します。
:::

::: exercise exr:msbl-l-of-u {level=3}
$U$ を $\kappa$ 上の通常の限外フィルターとし、$W = U \cap \mathbf{L}[U]$ とします。

1. $W$ が $\mathbf{L}[U]$ になるのはなぜですか? 「$W$ は $\kappa$ の通常の限外フィルターである」が $\mathbf{L}[U]$ で真であることを示します。したがって、$\kappa$ はそこで測定可能です。
2. $\mathbf{L}[U] = \mathbf{L}[W]$ を表示します。したがって、$\mathbf{L}[U]$ は「通常の限外フィルター $D$ の場合は $\mathbf{V} = \mathbf{L}[D]$」という文を満たします。
:::

::: exercise exr:msbl-real-valued {level=3 source=ulam1930}
$m : \mathcal{P}(S) \to [0, 1]$ がセクション 10.1 のプロパティ 1 ～ 3 を持ち、$m$ が原子を持たないとします。

1. $m(A) > 0$ と $\varepsilon > 0$ とします。 $0 < m(B) < \varepsilon$ で $B \subseteq A$ を検索します。
2. $m(A) > 0$ にしましょう。 $m(B) = m(A) / 2$ で $B \subseteq A$ を検索します。 $A$ の素のサブセットを段階的に収集します。各ステップで、測定可能な値の少なくとも半分であるセットを選択します。
3. $S$ を半分、四分の一などに切ります。部品の番号を 2 進数として使用し、マップ $\varphi : S \to [0, 1]$ を取得します。 $\nu(X) = m(\varphi^{-1}(X))$ が、各点 $x$ に対する $\nu(\{x\}) = 0$ を含む $[0, 1]$ のすべてのサブセットに関する測度であり、ルベーグ測度を拡張するものであることを示します。
4. $\omega_1$ にはプロパティ 1 ～ 3 の機能がないことを示します。$\beta < \omega_1$ にはインジェクション $f_\beta : \beta \to \omega$ を使用し、セット $A_{n, \xi} = \{\beta > \xi : f_\beta(\xi) = n\}$ を使用します。パート 3 のような措置が存在する場合、CH はどうなりますか?
:::

::: exercise exr:msbl-kunen {level=4 source=kunen1971}
この演習は @thm:msbl-kunen を証明します。 $j : \mathbf{V} \to \mathbf{V}$ を非自明な基本埋め込みとする。これは、$j$ を言及する数式に対して分離と置換が当てはまる任意のクラスです。 $\kappa_0 = \operatorname{crit}(j)$、$\kappa_{n + 1} = j(\kappa_n)$、$\lambda = \sup_n \kappa_n$とします。

1. $\lambda$ が枢機卿、$j(\lambda) = \lambda$ および $j(\lambda^+) = \lambda^+$ であることを示します。
2. $S = \{\beta < \lambda^+ : \operatorname{cf} \beta = \omega\}$ にしましょう。 $S$ が $\alpha < \kappa_0$ の定常集合 $S_\alpha$ の素和集合であることを示します。 $\xi < \lambda^+$ および $\eta < \lambda$ にはインジェクション $f_\beta : \beta \to \lambda$ とセット $\{\beta \in S : \beta > \xi, \ f_\beta(\xi) = \eta\}$ を使用します。 $\lambda^+$ 内の最大 $\lambda$ クラブの交差点がクラブであると使用できます。
3. $(T_\alpha)_{\alpha < \kappa_1}$ を $j$ の下のシーケンス $(S_\alpha)_{\alpha < \kappa_0}$ のイメージとする。セット $T_\alpha$ が静止しており、$S$ を素の部分に切断し、$\alpha < \kappa_0$ に対して $T_\alpha = j(S_\alpha)$ を示すことを示します。
4. 各 $\beta \in C \cap S$ に $j(\beta) = \beta$ を持つクラブ $C \subseteq \lambda^+$ があることを示します。
5. $\beta \in C \cap T_{\kappa_0}$ を見て矛盾を見つけてください。選択した公理はどこで使用しましたか?また、$j$ がすべての $\mathbf{V}$ に入るということはどこで使用しましたか?
:::

::: exercise exr:msbl-sixty {level=2 compute=true}
パッケージ `examples/F9/measurable` を使用します。 `Points(60)` のペアのシード $1, \dots, 20$ の 20 色 `Random(seed, 2)` を考えてみましょう。 `Homogeneous` が見つけた最大の同種集合は何ですか?また、`Bound` は何を約束しますか?最大サイズの同種のセットを見つける `Largest` と比較します。
:::

::: exercise exr:msbl-lean {level=2 lean=true}
Leanで @prop:msbl-least を述べて証明します。可算的に完全な限外フィルターは、インスタンス `CountableInterFilter (U : Filter α)` を持つ `U : Ultrafilter α` です。 「最小」という言葉は仮説になります。このような非主限外フィルターを備えた各タイプには、少なくとも `#α` 要素があります。結論は`CardinalInterFilter (U : Filter α) #α`です。
:::

## それについて話してください

- *友達に説明してください。* 可測基数が $\mathbf{V} = \mathbf{L}$ と矛盾する理由を @fig:msbl-scott で説明してください。 「超能力」という言葉は使わないでください。
- 大きな基数は存在することを証明できず、それらが一貫していることも証明できません。セットを研究する人はなぜセットを信じるのでしょうか?何があなたの考えを変えるでしょうか？
- *教えてください。* 6 人のグループがテーブルにいます。そのうちの 2 人はお互いを知っているか、または知りません。全員がお互いを知っている 3 人、または 2 人が知らない 3 人を見つけます。次に、$\kappa$ 人がいる場合、証明は何をするのかを尋ねます。
- プロジェクト: 色を選択する前に数ステップ先を参照するようにパッケージを変更します。 100 点で見つかったセットはどれくらい優れていますか?
