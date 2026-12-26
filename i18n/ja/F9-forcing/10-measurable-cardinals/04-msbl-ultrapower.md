---
title: 宇宙の超大国
---

F2 では、構造 $\mathfrak{B}$ の超強力な機能は、インデックス セットから $B$ までの関数のクラスで構成されます。ここで、$\mathfrak{B}$ として、リレーション $\in$ を持つユニバース $\mathbf{V}$ を取り上げます。これはセットではないので、3か所で注意しなければなりません。関数のクラスが大きすぎます。$\mathbf{V}$ の真実は 1 つの式ではなく、結果はセットではなくクラスになります。

$S$ をセットとし、$U$ を $S$ 上の限外フィルターとします。このセクションでは、*関数* $f, g, \dots$ は常にドメイン $S$ を持ち、値として任意のセットを持つ関数です。

## クラス

関数 $f$ および $g$ の場合、
$$ f =_U g \iff \{s \in S : f(s) = g(s)\} \in U, \qquad f \in_U g \iff \{s \in S : f(s) \in g(s)\} \in U . $$ {#eq:msbl-ult-relations}
F2 と同様に、$=_U$ という関係は同値関係であり、$\in_U$ はそれを尊重します。ただし、$U$ に $S$ ではないセットが含まれている場合、関数 $g$ と $g =_U f$ は適切なクラスを形成します。このセットの外側では、$g$ は任意の値を持つことができます。クラスは何かの要素になることはできません。 Dana Scott のトリックを使用し、可能な限り最低ランク (@def:cum-rank) の機能のみを保持します。

::: definition def:msbl-ultrapower (宇宙のウルトラパワー)
関数 $f$ の場合、$[f]$ を、$g =_U f$ を含むすべての $g$ のセットとし、$g' =_U f$ を含む $g'$ のランクが $g$ より小さいものがないようにします。 $U$ による **宇宙の超大国** はクラスです
$$ \operatorname{Ult}(\mathbf{V}, U) = \{[f] : f \text{ is a function with domain } S\} $$
$f \in_U g$ の場合に限り、$[f] \mathrel{E} [g]$ によって与えられる関係 $E$ を使用します。
:::

セット $[f]$ は空ではなく、いくつかの $V_\alpha$ に含まれているため、セットです。 $f =_U g$ の場合に限り、$[f] = [g]$ があります。したがって、$\operatorname{Ult}(\mathbf{V}, U)$ は、パラメーター $U$ を持つ式によって定義されるクラスであり、$E$ も同様です。 @fig:msbl-ultrapower は、同じクラスの 2 つの関数を示しています。

::: figure fig:msbl-ultrapower {fig=f9-msbl-ultrapower width=0.8}
$S$ 上の 2 つの関数 $f$ および $g$ は、大規模なセットに一致します。 $S$ の異なる部分の寸法は $0$ です。つまり、それらはウルトラパワーの同じ要素$[f] = [g]$です。
:::

## ウォシュの定理、公式ごとに

F2 では、Łoś (@thm:lsk-los) の定理は、すべての公式に関する 1 つのステートメントです。ここでは、それはあり得ません。タルスキーの定理 (@thm:inc-tarski) により、「$\varphi$ は $\mathbf{V}$ において真である」は、変数 $\varphi$ を含む式ではありません。したがって、スキーマ、つまり式ごとに 1 つの定理が得られます。式 $\varphi$ の場合、$\in$ が $E$ に置き換えられ、すべての量化子の範囲が $\operatorname{Ult}(\mathbf{V}, U)$ を超える場合に得られる式を $\varphi^{\operatorname{Ult}}$ とします。

::: theorem thm:msbl-los (宇宙に関するウォシュの定理)
$\varphi(x_1, \dots, x_n)$ を集合論の公式とする。 ZFC は以下を証明します: セット $S$ 上の各ウルトラフィルター $U$ およびドメイン $S$ を持つすべての関数 $f_1, \dots, f_n$、
$$ \varphi^{\operatorname{Ult}}([f_1], \dots, [f_n]) \iff \{s \in S : \varphi(f_1(s), \dots, f_n(s))\} \in U . $$ {#eq:msbl-los}
:::

::: proof
$\varphi$ では誘導を使用します。帰納は ZFC の外部で行われます。$\varphi$ の部分の証明から、$\varphi$ の証明を構築します。 @eq:msbl-losの右側のセットは$\| \varphi \|$と書きます。

$x_1 = x_2$ および $x_1 \in x_2$ の場合、クレームが定義となります。 $\neg \varphi$ および $\varphi \wedge \psi$ については、ウルトラフィルターに関する 2 つの事実から導き出されます。 $A \notin U$ の場合に限り $S \setminus A \in U$、$A \in U$ および $B \in U$ の場合に限り、$A \cap B \in U$。

$\varphi$ を $\exists y\, \psi(y, x_1, \dots, x_n)$ とします。 $\varphi^{\operatorname{Ult}}$ が $[f_1], \dots, [f_n]$ に対して true である場合、$\psi^{\operatorname{Ult}}$ が $[g], [f_1], \dots, [f_n]$ に対して true となるような関数 $g$ があります。 $\psi$ のクレームにより、セット $\| \psi(g, f_1, \dots, f_n) \|$ は $U$ に含まれます。これは $\| \varphi(f_1, \dots, f_n) \|$ のサブセットであるため、このセットは $U$ にも含まれます。

逆に$A = \| \varphi(f_1, \dots, f_n) \| \in U$とします。各 $s \in A$ には、$\psi(y, f_1(s), \dots, f_n(s))$ を含む $y$ があります。可能な $y$ は適切なクラスを形成できます。したがって、最もランクの低いもののセットを取得し、選択公理に従って、各 $s \in A$ に対してこのセットの要素 $g(s)$ を選択します。 $s \notin A$の場合は$g(s) = \emptyset$とします。続いて$A \subseteq \| \psi(g, f_1, \dots, f_n) \|$。したがって、このセットは $U$ にあり、$\psi$ の主張により、式 $\varphi^{\operatorname{Ult}}$ は $[f_1], \dots, [f_n]$ にも当てはまります。
:::

セット $x$ の場合、$c_x$ を、値 $x$ を持つ $S$ の定数関数とします。 @eq:msbl-los に定数関数を入れると、右側のセットは $S$ または $\emptyset$ になります。したがって、それぞれの $\varphi$ を取得します。
$$ \varphi^{\operatorname{Ult}}([c_{x_1}], \dots, [c_{x_n}]) \iff \varphi(x_1, \dots, x_n) . $$ {#eq:msbl-constants}
特に、ZFC の各公理は $\operatorname{Ult}(\mathbf{V}, U)$ に当てはまります。これは各限外フィルターに当てはまり、$\omega$ の限外フィルターにも当てはまります。

## ウルトラパワーがしっかりと確立されているとき

$\operatorname{Ult}(\mathbf{V}, U)$ と $\mathbf{V}$ を比較したいので、そのために推移クラスが必要です。リレーションを持つクラスは、そのリレーションが十分に根拠があり、集合的で拡張的である場合、推移的な崩壊を起こします。

::: theorem thm:msbl-ultrapower-wf (十分に根拠のある超大国)
$U$ をセット $S$ の限外フィルターとします。 $\operatorname{Ult}(\mathbf{V}, U)$ の関係 $E$ は、$U$ が可算完全である場合にのみ十分に確立されます。この場合、$(\operatorname{Ult}(\mathbf{V}, U), E)$ から $(M, \in)$ までの推移クラス $M$ が 1 つと、同型 $\pi$ が 1 つだけ存在します。
:::

::: proof
証明は 3 つの部分から構成されます。 $U$ が可算完全である場合、$E$ の無限減少シーケンスは、ある点 $s$ での集合の減少シーケンスを与えます。 $U$ が可算的に完全でない場合は、減少するシーケンスを書き留めます。良いケースでは、$E$ での再帰により崩壊が発生します。

*可算的に完全なウルトラフィルター。* $U$ が可算的に完全であるとします。また、ウルトラパワーの要素の空でないセットには、$E$ の最小要素がないと仮定します。次に、$n$ ごとに関数 $f_0, f_1, \dots$ と $[f_{n + 1}] \mathrel{E} [f_n]$ を選択できます。セット $B_n = \{s : f_{n + 1}(s) \in f_n(s)\}$ は $U$ 内にあり、$\bigcap_n B_n$ も同様です。この交差点で$s$に乗ります。次に、$f_0(s) \ni f_1(s) \ni f_2(s) \ni \dots$、基礎の公理に反します。

*その他の限外フィルター。* $n \in \omega$ を $\bigcap_n A_n \notin U$ とすると、$A_n \in U$ になります。この共通部分の補数が $U$ にあるため、$A_n$ を $A_0 \cap \dots \cap A_n$ に置き換えてから、各セットから $\bigcap_n A_n$ を削除できます。したがって、$A_0 \supseteq A_1 \supseteq \dots$ および $\bigcap_n A_n = \emptyset$ と仮定できます。 $s \in S$ の場合、$r(s)$ を $n$ と $s \in A_n$ (有限) の数とし、$f_n(s) = \max(r(s) - n, 0)$ とします。 $s \in A_n$の場合は$r(s) \ge n + 1$があるので、$f_{n + 1}(s) \in f_n(s)$となります。したがって、各 $n$ に対する $[f_{n + 1}] \mathrel{E} [f_n]$、および $E$ は十分に根拠がありません。

*崩壊。* $U$ を可算的に完了させましょう。 @thm:msbl-los によるウルトラパワーでは拡張性の公理が真であるため、関係 $E$ は *拡張的* です。これは *セットに似ています*: $[g] \mathrel{E} [f]$ の場合、メジャー $0$ のセットで $g$ を変更し、すべての $s$ について $g(s) \in f(s) \cup \{\emptyset\}$ を取得できます。この種の関数はセットを形成するため、$[g]$ と $[g] \mathrel{E} [f]$ はセットを形成します。

@thm:absm-recursion により、$\operatorname{Ult}(\mathbf{V}, U)$ にはクラス関数 $\pi$ が 1 つだけ存在します。
$$ \pi(x) = \{\pi(y) : y \mathrel{E} x\} . $$ {#eq:msbl-collapse}
$M$ をその値のクラスとします。この場合、$M$ は推移的であり、$y \mathrel{E} x$ は $\pi(y) \in \pi(x)$ を暗黙的に示します。残りは集合に関するモストウスキーの定理 (@thm:tfr-mostowski) と同じです。まず、$\pi$ は単射です。そうでない場合は、$E$ に対して最小の $x$ を選択し、一部の $x' \ne x$ に対しては $\pi(x) = \pi(x')$ を使用します。 $E$ は十分に確立されており、セットに似ているため、1 つあります。 $y \mathrel{E} x$ の場合は、$\pi(y) = \pi(y')$ を備えた $y' \mathrel{E} x'$、および $x$ の選択による $y = y'$ があります。 $y' \mathrel{E} x'$ の場合は、$\pi(y) = \pi(y')$ を備えた $y \mathrel{E} x$、そして再び $y = y'$ があります。したがって、$x$ と $x'$ は、$E$ と $x = x'$ と同じ要素を持ちます。次に、$\pi(y) \in \pi(x)$ の場合は、$z \mathrel{E} x$ の場合は $\pi(y) = \pi(z)$ になります。つまり、$y = z$と$y \mathrel{E} x$です。推移クラスへの同型は @eq:msbl-collapse を満たす必要があるため、$\pi$ と $M$ は一意です。
:::

この証明における「クラス」という言葉は、常に定義のあるクラスを意味します。ここで、$M$ および $\pi$ の定義では、パラメーター $U$ のみが使用されます。 「すべての推移的クラス」に関する定理もまたスキーマです。

@eq:msbl-descending の関数は偶然ではないことがわかります。セクション 10.1 の表は、$S = \omega$ および $A_n = \{k : k > n\}$ の 2 番目の部分の証明です。

## 埋め込み

これから $U$ を可算的に完成させましょう。クラス $\operatorname{Ult}(\mathbf{V}, U)$ を忘れて、その崩壊 $M$ を操作します。 $M$ の要素 $\pi([f])$ に対して $[f]$ と書きます。したがって、$M$ の各要素は、$S$ 上の一部の関数 $f$ では $[f]$ となり、
$$ [f] \in [g] \iff \{s : f(s) \in g(s)\} \in U, \qquad [f] = [g] \iff \{s : f(s) = g(s)\} \in U . $$ {#eq:msbl-brackets}
セット $x$ の場合は $j(x) = [c_x]$ とします。これはクラス関数 $j : \mathbf{V} \to M$ を定義します。

$\pi$ は同型であるため、@thm:msbl-los は $M$ に対して真です。各式 $\varphi$ について、相対化 $\varphi^M([f_1], \dots, [f_n])$ は、$\{s : \varphi(f_1(s), \dots, f_n(s))\} \in U$ の場合にのみ真となります。定数関数を使用すると、次のようになります。
$$ \varphi(x_1, \dots, x_n) \iff \varphi^M(j(x_1), \dots, j(x_n)) . $$ {#eq:msbl-elementary}

$M$とは何ですか?これは推移的なクラスであり、ZFC の各公理はその中で真です。すべての順序数が含まれます。 $\alpha$ が順序数の場合、$j(\alpha)$ は $M$ の順序数であり、$j$ は順序数上で増加します。したがって、順序数上の増加マップは引数を下回ることはないので、$j(\alpha) \ge \alpha$ になります。 $M$ は推移的であるため、$\alpha \in M$ となります。したがって、$M$ は、選択公理が真である [[inner-model]] です。

$U$ がプリンシパルの場合、新しいものは何も表示されません。$M = \mathbf{V}$ および $j$ が ID (@exr:msbl-principal-ult) です。次のセクションでは、可測基数上の非主 $U$ を見ていきます。この場合、$M$ は $\mathbf{V}$ ではなく、$j$ は順序数を移動します。

::: check chk:msbl-ultrapower
1. $U$ を $S$ の限外フィルターにします。超能力のどの要素が空集合の定義を満たすでしょうか? $=_U$ のクラス内のすべての関数を説明します。
2. 2 つの関数 $a$ と $b$ を $f(s) = \{a(s), b(s)\}$ とします。 $M$ で $[f] = \{[a], [b]\}$ を表示します。
3. @thm:msbl-los の証明では、$U$ が単なるフィルターではなく限外フィルターであることがどこで使用されていますか?
4. $U$ を $\omega$ の非プリンシパル限外フィルターとします。 「順序数の無限減少シーケンスは存在しない」という文は、$\operatorname{Ult}(\mathbf{V}, U)$ では当てはまります。これが @eq:msbl-descending と矛盾しないのはなぜですか?
:::
