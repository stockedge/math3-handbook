---
title: 再帰は絶対的です
---

$x$ のランクは、$x$ の要素のランクから定義されます。 $M$ を推移的とし、$x \in M$ とします。 $\operatorname{rank}(x)$ の計算は、$x$ の要素、その要素などに進み、$M$ に残ります。 $M$ が計算全体を 1 つのセットとして書き出すこともできる場合、$M$ は正しい値を見つけます。 $x = \{\{1\}, 2\}$ の場合、このセットは機能です
$$ \{(0, 0), \ (1, 1), \ (\{1\}, 2), \ (2, 2)\} $$
$\operatorname{TC}(x)$、および$\operatorname{rank}(x) = \max(2, 2) + 1 = 3$。

## クラスの再帰

F3 は、順序数 (@thm:tfr-recursion) および十分な根拠のある関係を持つセット (@thm:tfr-recursion-wf) での再帰を証明します。授業ではそれが必要です。 $A$ をクラス、$R$ をペアのクラスとします。 $x \in A$ の場合は $\operatorname{pred}_R(x) = \{y \in A : y \mathrel{R} x\}$ にします。各 $\operatorname{pred}_R(x)$ がセットである場合、$R$ は $A$ 上で *セットに似ている* と言います。空ではない各集合 $X \subseteq A$ に $R$ 最小要素がある場合、$R$ は $A$ に対して「十分に根拠がある」と言えます。たとえば、$\in$ は集合に似ており、基礎の公理によって $\mathbf{V}$ に十分に基礎づけられています。

::: theorem thm:absm-recursion (再帰は絶対的です)
$R$ をクラス $A$ 上の十分に根拠のある集合のような関係とし、$G$ を集合のすべてのペア上の 2 つの変数のクラス関数とします。

1. べき乗集合公理を使用しない ZF は、次のようなドメイン $A$ を持つクラス関数 $F$ が 1 つだけ存在することを証明します。
$$ F(x) = G(x, F \restriction \operatorname{pred}_R(x)) \quad \text{for each } x \in A . $$ {#eq:absm-recursion}
2. $M$ を、累乗集合公理を持たない ZF の公理が真である推移クラスとする。 $A$、$R$、および $G$ が、$M$ のパラメーターを含む式で与えられ、$M$ に対して絶対値であり、各 $x \in A \cap M$ に対して $\operatorname{pred}_R(x) \in M$ であるとします。次に、$F$ は $M$ に対して絶対的です。各 $x \in A \cap M$ には、$F(x) \in M$ と $F^M(x) = F(x)$ があります。
:::

パート 2 の関数 $F^M$ は、$M$ がパート 1 を自分自身で読み込んだときに取得する関数です。 $G$ が絶対であるということは、@def:absm-absolute による $x, s \in M$ の $G(x, s) \in M$ も意味します。 $M$ は独自の置換ケースでこれらの式を使用するため、パラメーターは $M$ 内にある必要があります。最初に読むときは、パート 1 の証明をスキップして、パート 2 を読んでください。

::: proof
*パート 1.* 各 $y \in d$ の $\operatorname{pred}_R(y) \subseteq d$ の場合、セット $d \subseteq A$ は *閉じられている*と言います。 *近似*は、定義域 $d$ が閉集合であり、各 $y \in d$ に $s(y) = G(y, s \restriction \operatorname{pred}_R(y))$ を持つ関数 $s$ です。

*2 つの近似 $s$ と $s'$ は、両方が定義されている場合には一致します。* 一致しない場合は、$X$ を $y \in \operatorname{dom} s \cap \operatorname{dom} s'$ と $s(y) \ne s'(y)$ のセットとし、$y$ を $X$ の $R$ 最小要素とします。この場合、$\operatorname{pred}_R(y)$ は両方のドメインのサブセットであり、$s$ と $s'$ はそれに同意します。つまり、$s(y) = G(y, s \restriction \operatorname{pred}_R(y)) = G(y, s' \restriction \operatorname{pred}_R(y)) = s'(y)$、$y$の選択に対してです。

*各 $x \in A$ は閉集合内にあります。* $d_0 = \{x\}$ と $d_{n+1} = \bigcup \{\operatorname{pred}_R(y) : y \in d_n\}$ とします。これらのセットは、$\omega$ 上の置換、結合、再帰によって存在し、$\operatorname{cl}(x) = \bigcup_{n} d_n$ は閉じられます。これは、$x$ を含む最小閉集合です。

*それぞれの $x \in A$ は近似の範囲内にあります。* これが $x$ に対して false であると仮定します。 $X$ を近似のない領域にある $y \in \operatorname{cl}(x)$ のセットとする。 $x$ が含まれているため、$R$ 最小要素 $y$ があります。各 $z \in \operatorname{pred}_R(y)$ は $\operatorname{cl}(x)$ にあり、$X$ にはありません。そのため、そのドメインには $z$ との近似値があります。 $s_z$ から $\operatorname{cl}(z)$ までの制限も近似値であり、ドメイン $\operatorname{cl}(z)$ を持つ唯一のものです。差し替え合体で$s = \bigcup \{s_z : z \in \operatorname{pred}_R(y)\}$がセットになります。関数 $s_z$ は、そのうち 2 つが定義されている箇所で一致するため、$s$ は近似値であり、$\operatorname{pred}_R(y) \subseteq \operatorname{dom} s$ となります。 $y$ は近似の領域にないため、$y \notin \operatorname{dom} s$ が得られます。したがって、$s \cup \{(y, G(y, s \restriction \operatorname{pred}_R(y)))\}$ は関数です。これは $y$ をその領域で近似したものであり、これは矛盾しています。

したがって、次の式で $F(x) = v$ を定義できます。
$$ \exists s\ (s \text{ is an approximation} \wedge x \in \operatorname{dom} s \wedge s(x) = v) . $$ {#eq:absm-再帰式}
この $F$ は $A$ 上のクラス関数であり、その定義域上の各近似と一致します。したがって、@eq:absm-recursionを満たします。 $F'$ も満たす場合、$F'$ から $\operatorname{cl}(x)$ までの制限は近似値であるため、$F'(x) = F(x)$ になります。

*パート 2.* まず、パート 1 が $M$ 内で適用できることを確認します。 $x \in A \cap M$にしましょう。 $A$ と $R$ が絶対であるため、$M$ という意味での $x$ の前任者のセットは $\{y \in M : y \in A \wedge y \mathrel{R} x\}$ です。 $\operatorname{pred}_R(x) \in M$ と $M$ は推移的であるため、これは $\operatorname{pred}_R(x)$ です。つまり、$M$ は、$R$ が集合のようなものであると言っています。 $M$ は、$R$ が十分に根拠があるとも述べています。$X \subseteq A$ を持つ空ではない $X \in M$ には、$\mathbf{V}$ 内の $R$ 最小要素 $y$ があり、$y \in X \subseteq M$ は、$M$ 内の $R$ 最小要素です。したがって、パート 1 は $M$ に当てはまり、$M$ の値を持つ $A \cap M$ 上のクラス関数 $F^M$ を与えます。

次に、$M$については「$s$は近似値である」が絶対です。 $s \in M$ をドメイン $d$ を持つ関数としましょう。 「$d \subseteq A$」と「$d$ は閉じています」は、$\operatorname{pred}_R(y)$ がそうであるため、$M$ でも同じ意味になります。 $y \in d$ の場合、集合した $s \restriction \operatorname{pred}_R(y)$ が $M$ に分離されて $M$ にあり、同じ意味になります。 $G$ は絶対値であるため、方程式 $s(y) = G(y, s \restriction \operatorname{pred}_R(y))$ は、それが真である場合にのみ、$M$ で真となります。

ここで、$x \in A \cap M$ と $v = F^M(x)$ とします。 $M$における@eq:absm-recursion-formulaにより、$s(x) = v$では$M$に近似となる$s \in M$が存在します。 $s$ は近似値なので、$F(x) = s(x) = v$ となります。つまり$F(x) = F^M(x) \in M$。
:::

::: remark rem:absm-finite-list (公理は有限に多くあれば十分です)
$A$、$R$、$G$ の与えられた式について、パート 1 の証明では有限個の分離と置換のケースが使用されます。したがって、パート 2 は、特定の有限リスト $\Lambda$ の公理が真である推移クラス $M$ ごとに当てはまります。リストは、$A$、$R$、および $G$ に依存します。 $M$ は公理の有限リストのみを満たすため、セクション 1.7 ではこれが必要です。
:::

## 次に続くこと

::: proposition prop:absm-recursive-notions (再帰によって定義される概念)
$M$ を、累乗集合公理を持たない ZF の公理が真である推移クラスとする。次に、$\omega \in M$ と $V_\omega \in M$ ですが、これらの関数は $M$ に対して絶対的です。

1. $x \mapsto \operatorname{TC}(x)$と$x \mapsto \operatorname{rank}(x)$。
2. 順序数の合計 $\alpha + \beta$、積 $\alpha \cdot \beta$、およびべき乗 $\alpha^\beta$ (累乗は $\alpha \ge 1$)。
3. Ackermann の $\omega$ 上の関数 $d$ は遺伝的に有限な集合にコードを送信し、$n \in \omega$ には $n \mapsto V_n$ を送信します。
4. 式のコードのセット、およびセット $A \in M$、コード $\varphi$、および $A$ の値を持つ割り当て $a$ 間の関係 $(A, \in) \models \varphi[a]$。
:::

::: proof
関数ごとに、$A$、$R$、$G$ を与えます。いずれの場合も、$A$ と $R$ は絶対的であり、$M$ の点の前身は $M$ でセットを形成し、$G$ は @prop:absm-basic-notions によって絶対的である関数から作成されます。

*パート 1.* $A = \mathbf{V}$ とし、$R$ を $\in$ とし、$\operatorname{pred}_R(x) = x$ とします。クロージャーには、$\operatorname{TC}(x) = x \cup \bigcup_{y \in x} \operatorname{TC}(y)$ 以降、$G(x, s) = x \cup \bigcup \operatorname{ran} s$ を使用します。順順序数のセットの最高値はその和集合 (@prop:cum-rank-properties) であるため、ランクについては $G(x, s) = \bigcup \{\beta \cup \{\beta\} : \beta \in \operatorname{ran} s\}$ を使用します。

*パート 2.* $A = \mathbf{Ord}$ を $\in$ にして、$\alpha \in M$ を修正します。再帰は次のとおりです。
$$ \alpha + \beta = \alpha \cup \{\alpha + \gamma : \gamma < \beta\}, \qquad \alpha \cdot \beta = \bigcup_{\gamma < \beta} (\alpha \cdot \gamma + \alpha) , $$
そして$\alpha^\beta = 1 \cup \bigcup_{\gamma < \beta} (\alpha^\gamma \cdot \alpha)$。最初の再帰では合計が絶対値になります。そうすれば、製品の機能 $G$ や、製品のパワーの中で使用される可能性があります。

*パート 3.* セット $\omega$ は、@prop:absm-axiom-tests のパート 7 によって $M$ に含まれます。 $A = \omega$ とし、2 進数 $n$ のビット $m$ が 1 の場合は $m \mathrel{R} n$ とします。パート 2 により、$2^m$ のべき乗が であるため、この関係は絶対的です。@thm:zfc-ackermann により、関数 $d$ は $d(n) = \{d(m) : m \mathrel{R} n\}$ によって与えられるため、$G(n, s) = \operatorname{ran} s$ になります。 $M$に置き換えると、$d$の範囲$V_\omega$が$M$になります。続いて$V_n = \{x \in V_\omega : \operatorname{rank}(x) < n\}$。

*パート 4.* タプル $(0, i, j)$、$(1, i, j)$、$(2, \varphi)$、$(3, \varphi, \psi)$、$(4, i, \varphi)$ によって、$x_i \in x_j$、$x_i = x_j$、$\neg \varphi$、$\varphi \wedge \psi$、$\exists x_i\, \varphi$ をコーディングします。ここでは $i, j \in \omega$ であり、タプルの一部は推移閉包内にあります。他の記号は略語です。すべてのコードは$V_\omega$にあります。 「$x$ はコードです」は、関係 $y \in \operatorname{TC}(x)$ を持つ $V_\omega$ の再帰です。 $x$ がこれらのタプルの 1 つであり、その部分がコード、または $i$ および $j$ の数値である場合、$x$ はコードです。

実のところ、$A \in M$を修正してください。割り当ては、$\omega$ の有限サブセットから $A$ への関数 $a$ です。すべての割り当てのセットは、$n$ 要素を持つ割り当てのセットの結合として、$M$ 内にあります。これらのセットは、一度に 1 つのペアを追加する $n$ の再帰から得られます。 $\operatorname{Sat}(\varphi)$ を、$\varphi$ のすべての自由変数で定義され、その $(A, \in) \models \varphi[a]$ に対して定義される割り当て $a$ のセットとする。たとえば、$a$ が $\exists x_i\, \varphi$ の自由変数で定義されており、一部の $b \in A$ に $a[i \mapsto b] \in \operatorname{Sat}(\varphi)$ がある場合は、$a \in \operatorname{Sat}(\exists x_i\, \varphi)$ となります。ここで、$a[i \mapsto b]$ は、$i$ の値が $b$ に変更された割り当て $a$ です。他のコードの条項も同じ種類です。したがって、$\operatorname{Sat}$ はコードの再帰であり、その関数 $G$ 内のすべての量化子は、$A$、$\omega$、または割り当てのセットによって制限され、これらのセットは $M$ 内にあります。
:::

パート 4 では、推移モデルは集合内の真実について誤ることはできないと述べています。 $A \in M$ と $M$ が $(A, \in)$ が ZFC のモデルであると言っている場合、それは 1 つです。

関数 $\alpha \mapsto V_\alpha$ はリストにありません。 $\alpha > \omega$ の場合、集合 $V_\alpha$ はべき乗集合から計算されます。べき乗集合公理が $M$ で true の場合、ランクは絶対であるため、この関数は $M$ で $V_\alpha^M = V_\alpha \cap M$ を与えます。

## 十分な根拠のある関係

::: proposition prop:absm-well-founded (根拠のあることは絶対である)
$M$ を、累乗集合公理を持たない ZF の公理が真である推移クラスとする。 $A \in M$ と $R \in M$ を $A$ 上の関係とする。次に、「$R$ は $A$ で十分に根拠がある」が $M$ で真である場合に限り、$R$ は $A$ で十分に根拠があるとなります。
:::

::: proof
$R$ を $A$ に基づいて確立しましょう。ステートメントは $\Pi_1$ なので、@cor:absm-sigma-one によって $M$ になります。

次に、$M$ でステートメントが true であるとします。 $M$ の @thm:absm-recursion のパート 1 を、セット $A$、リレーション $R$、関数 $G(x, s) = \bigcup \{\beta \cup \{\beta\} : \beta \in \operatorname{ran} s\}$ に使用します。 $A$ から $M$ の順序数に関数 $\rho \in M$ を与え、$y \mathrel{R} x$ の場合は常に $\rho(y) < \rho(x)$ になります。 $M$に交換によるセットです。 「関数」、「順序」、「$<$」は絶対値であるため、$\rho$ は $\mathbf{V}$ と同じプロパティを持ちます。 $M$ であろうとなかろうと、$X \subseteq A$ を空ではないセットとする。順序数 $\rho(x)$ と $x \in X$ には、少なくとも 1 つの $\rho(m)$ があります。次に、$y \in X$ には $y \mathrel{R} m$ がないため、$m$ は $X$ の $R$ 最小になります。
:::

関数 $\rho$ は、$A$ のすべてのサブセット、および $M$ が持たないサブセットに関するステートメントの証人です。したがって、「$R$ は十分に根拠がある」は、ZF では $\Delta_1$ です。これは、「$A$ から順序数への関数があり、$R$ に沿って増加している」と同等です。

::: example ex:absm-false-well-founded (小さすぎるモデル)
$\omega$ に $R = \{(2n + 2, 2n) : n \in \omega\}$ を付けます。偶数の集合には $R$ 最小要素がないため、$R$ は十分に根拠がありません。

$M$ を、$\omega$ と $R$ を含む最小推移性セットとする。 $M$ 内の $\omega$ の唯一の無限サブセットは $\omega$ 自体であり、$1$ はその中の $R$ 最小です。空ではない有限集合では、最大の要素は $R$-minimal です。したがって、「$R$ は $\omega$ で十分に根拠がある」は $M$ にも当てはまります。形名$M$には偶数の設定がありません。 $M$ では分離が失敗し、$\rho$ を与える再帰も失敗します。
:::

::: check chk:absm-recursion
1. ランクの再帰については、$x = \{1, \{\{1\}\}\}$ を含む最小のドメインで近似を記述します。
2. $M$ をべき乗集合公理のない ZF の推移モデルとし、$\alpha, \beta \in M$ を順序数とします。なぜ$\alpha + \beta \in M$なのか？ $\omega + \omega \in M$ですか？
3. @ex:absm-false-well-founded では、@prop:absm-well-founded の証明では何が起こるでしょうか? $M$で実行できないステップはどれですか?
:::
