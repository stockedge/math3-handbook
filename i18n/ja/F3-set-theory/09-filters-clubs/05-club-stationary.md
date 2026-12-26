---
title: 対角交点と定常集合
---

@thm:club-club-filter までに、クラブに集まるクラブの数は $\kappa$ よりも少なくなります。 $\kappa$ クラブの場合、これは失敗します。$\alpha < \kappa$ のテール $\{\xi : \xi > \alpha\}$ はクラブであり、それらの交差点は空です。交差点の斜めの形状はこれを修復します。全体を通して、$\kappa$ は通常の数えられない枢機卿です。

::: definition def:club-diagonal-intersection (斜め交差点)
それぞれの $\alpha < \kappa$ を $X_\alpha \subseteq \kappa$ とします。シーケンスの**対角交差**は次のとおりです。
$$
\mathop{\Delta}_{\alpha < \kappa} X_\alpha = \{\xi < \kappa : \xi \in X_\alpha \text{ } \alpha < \xi\}。
$$ {#eq:クラブ対角}
:::

::: lean def:club-diagonal-intersection
:::

点 $\xi$ は、インデックスが $\xi$ より小さいシーケンスの各セット内にある場合、対角の交差点にあります。 $\alpha \ge \xi$ の場合は $X_\alpha$ である必要はありません。尾部の場合、$\alpha < \xi$ ごとに $\xi > \alpha$ となるため、尾部の対角線の交点はすべて $\kappa$ になります。 @fig:club-diagonal は定義を表として示します。

::: figure fig:club-diagonal {fig=f3-club-diagonal width=0.75}
各セット $X_\alpha$ の行と各 $\xi$ の列を持つテーブル。ドットは $\xi \in X_\alpha$ を示します。斜線の三角形内の、対角線 $\alpha < \xi$ より上のセルのみがカウントされます。列 $\xi$ は、三角形の各セルにドットがある場合、対角線の交差点に色で表示されます。
:::

::: proposition prop:club-diagonal (クラブの斜めの交差点)
$C_\alpha$ が各 $\alpha < \kappa$ の $\kappa$ 内のクラブである場合、$\Delta_{\alpha < \kappa} C_\alpha$ は $\kappa$ 内のクラブになります。
:::

::: proof
$D_\alpha = \bigcap_{\beta \le \alpha} C_\beta$ にしましょう。 $\kappa$ よりも少ないクラブの交差点なので、@thm:club-club-filter によるクラブです。シーケンス $(D_\alpha)$ は減少し、各 $\beta < \xi$ の $\xi \in C_\beta$ の場合に限り、各 $\alpha < \xi$ の $\xi \in D_\alpha$ が減少します。したがって、2 つのシーケンスには同じ対角交差 $C$ があり、$(C_\alpha)$ が減少すると仮定できます。

*クローズ済み* $\sup (C \cap \xi) = \xi$で$\xi < \kappa$を限界とし、$\alpha < \xi$とします。 $\alpha < \nu < \xi$ を含む各 $\nu \in C$ は、$C$ の定義により、$C_\alpha$ 内にあります。したがって、$\sup (C_\alpha \cap \xi) = \xi$、および$C_\alpha$が閉じているため、$\xi \in C_\alpha$になります。これは各 $\alpha < \xi$ に当てはまりますので、$\xi \in C$ になります。

*無制限。* $\beta < \kappa$ とします。 $\beta_0 = \beta$ とし、$\beta_{n+1}$ を $\beta_n$ より上の $C_{\beta_n}$ の最小要素とします。 $\xi = \sup_n \beta_n$にしましょう。次に、$\operatorname{cf} \kappa > \omega$ なので、$\xi < \kappa$、$\xi$ が制限です。 $\alpha < \xi$ とし、$n$ を $\alpha < \beta_n$ とします。 $m \ge n$、$\beta_{m+1} \in C_{\beta_m} \subseteq C_\alpha$の順に順番が減っていくので。つまり、$\sup (C_\alpha \cap \xi) = \xi$と$\xi \in C_\alpha$です。したがって、$\xi \in C$、および $\xi > \beta$。
:::

::: lean prop:club-diagonal
:::

クラブが他のクラブと出会う。このプロパティを持つセットについては、この章の残りの部分で説明します。

::: definition def:club-stationary (Stationary set)
$\kappa$ の各クラブ $C$ の $S \cap C \ne \emptyset$ の場合、セット $S \subseteq \kappa$ は $\kappa$ で **固定**です。
:::

::: lean def:club-stationary
:::

2 つのクラブが 1 つのクラブ内で出会うため、各クラブは静止しています。より一般的には、クラブ フィルター内の各セットは固定されています。集合は、その補集合にクラブが含まれている場合には正確には定常ではないため、非定常集合はクラブ フィルターに対する理想双対、つまり *非定常イデアル* を形成します。 $S$ が固定で、$C$ がクラブの場合、$S \cap C$ は固定です (各クラブ $D$、$S \cap C \cap D = S \cap (C \cap D) \ne \emptyset$)。定常セットが $\kappa$ セット $S_i$ よりも少ない集合である場合、一部の $S_i$ は定常です。そうでない場合は、$i$ ごとに $S_i$ から独立したクラブ $C_i$ を取得します。クラブ $\bigcap_i C_i$ は $S$ から切り離されており、矛盾しています。

固定セットはクラブである必要も、クラブを含む必要もありません。 $\omega_2$ では、共終性 $\omega$ の順序数が例を示します。

::: proposition prop:club-cof-omega-stationary (クラブではない据え置きセット)
セット $S = \{\alpha < \omega_2 : \operatorname{cf} \alpha = \omega\}$ は $\omega_2$ 内に固定されており、クラブではありません。
:::

::: proof
*固定。* $C$ を $\omega_2$ のクラブとします。 $C$ は無制限であるため、$C$ の $c_0 < c_1 < \dots$ を選択できます。各 $c_{n+1}$ は、$c_n$ より上の $C$ の最小要素です。 $\alpha = \sup_n c_n$にしましょう。次に、$\omega_2$ が通常であるため、$\alpha < \omega_2$、$C$ が閉じているため、$\alpha \in C$ になります。セット $\{c_n : n \in \omega\}$ は $\alpha$ の最終であり、オーダー タイプ $\omega$ を持つため、$\operatorname{cf} \alpha = \omega$ および $\alpha \in S$ になります。

*クローズされていません。* 各 $\xi < \omega_1$ について、順序数 $\omega \cdot (\xi + 1) = \omega \cdot \xi + \omega$ は共終性 $\omega$ を持つため、$S$ になります。これらの順序数は $\omega_1$ では最終なので、$\sup (S \cap \omega_1) = \omega_1$ になります。ただし、$\operatorname{cf} \omega_1 = \omega_1$、したがって $\omega_1 \notin S$、および $S$ は閉じられていません。
:::

$c_0 < c_1 < \dots$ の代わりに長さ $\omega_1$ を増加させるシーケンスを使用した同じ証明は、共終順序数 $\omega_1$ が $\omega_2$ (@exr:club-stationary-unbounded) の定常集合を形成することを示しています。このセットは $S$ とは独立しています。したがって、$S$ にもその補完にもクラブは含まれておらず、$\omega_2$ のクラブ フィルターはウルトラフィルターではありません。

::: check chk:club-stationary
1. $X_\alpha = \{\xi : \xi > \alpha + 1\}$ の $\Delta_{\alpha < \omega_1} X_\alpha$ を検索します。
2. 後続順序数のセットは $\omega_1$ に固定されていますか?
3. $S \subseteq \omega_1$ を静止させます。 $S \setminus A$ が各可算集合 $A$ に対して静止していることを示します。
:::
