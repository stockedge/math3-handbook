---
title: 2つのステップ
---

ここで、Martin の公理のモデルが必要になります。計画では、フィルタを次々に追加する予定です。各ステップで、ポセットは到達した拡張内にあり、最初のモデルにはポセットが含まれていない可能性があります。このような 2 つのステップが、最初のモデルのポセットを使用した 1 つのステップであることを示します。

全体を通して、$M$ は ZFC の可算推移モデルであり、$\mathbb{P} \in M$ は強制法ポーズセットです。

## M にはない 2 番目のポーズセット

製品 $\mathbb{P} \times \mathbb{Q}$ には、$M$ (@thm:pcar-product) の両方のポーズセットが必要です。こちらは$M$には存在しない2つ目のポーズセットです。

::: example ex:itma-second-poset (最初のステップでは 2 番目のポーズセットを選択します)
各 $n \in \omega$ について、$C_n$ を $n + 3$ 要素、つまり要素 $a_n$ とその下にあるペアごとに互換性のない要素 $n + 2$ を持つ小さなポーズセットとします。すべての $C_n$ を並べて配置し、最大の 1 つの要素 $\mathbb{1}$ をそれらの上に配置します。

$\mathbb{P} = \operatorname{Fn}(\omega, 2)$ とし、$G$ を $M$ 上の $\mathbb{P}$ の汎用とし、$c = \bigcup G$ を新しい実数とします。 $M[G]$ では、$\mathbb{Q}$ が $\mathbb{1}$ と、$C_n$ と $c(n) = 1$ のコンポーネントで構成されます。

$M$ のポセットは $\mathbb{Q}$ と同型ではありません。たとえば、$S \in M$ が $\mathbb{Q}$ と同型であるとします。次に、$S$ の要素の厳密にその下に $n + 2$ 要素がある場合に限り、$c(n) = 1$ となります。 ($\mathbb{1}$ には無限の数があります。) したがって、$M$ は $S$ から $c$ を計算できます。ただし、$c \notin M$（@lem:cnch-rows）。

しかし、$M$ には $\mathbb{Q}$ の *名前* があります。
$$ \dot{\mathbb{Q}} = \{(\check{\mathbb{1}}, \emptyset)\} \cup \{(\check{x}, p) : p \in \mathbb{P} \text{ and there is an } n \in \operatorname{dom}(p) \text{ with } p(n) = 1 \text{ and } x \in C_n\} . $$ {#eq:itma-2 番目の名前}
$p = \{(0, 1), (2, 0)\}$ にしましょう。次に、$p$ は、$a_0$ が 2 番目のポーズセットにあり、$a_2$ がそこにないことを認識します。 $a_1$の質問を決定するものではありません。より強い条件 $p \cup \{(1, 1)\}$ は、$a_1$ がその中にあることを知っています。
:::

したがって、両方のステップの条件は $(p, \dot{q})$ のペアです。ここで、$p$ は、$\dot{q}$ が 2 番目のポーズセットの要素に名前を付けることを*知っています*。

## 2ステップのポーズセット

$\dot{\mathbb{Q}}$、$\dot{\le}$、および $\dot{\mathbb{1}}$ を $M^{\mathbb{P}}$ 内の名前とし、$\mathbb{1}$ が $(\dot{\mathbb{Q}}, \dot{\le}, \dot{\mathbb{1}})$ を強制法ポセットとするようにします。要するに、$\dot{\mathbb{Q}}$ は *ポーズセットの名前* であると言います。 $\dot{\mathbb{1}} \in \operatorname{dom}(\dot{\mathbb{Q}})$とする。これは損ではありません。値を変更せずに、ペア $(\dot{\mathbb{1}}, \mathbb{1})$ を名前 $\dot{\mathbb{Q}}$ に追加できます。

::: definition def:itma-two-step (2 段階の反復)
**2 ステップの反復** $\mathbb{P} * \dot{\mathbb{Q}}$ は、$(p, \dot{q})$ と次のすべてのペアのセットです。
$$ p \in \mathbb{P}, \qquad \dot{q} \in \operatorname{dom}(\dot{\mathbb{Q}}), \qquad p \Vdash \dot{q} \in \dot{\mathbb{Q}} . $$ {#eq:itma-pairs}
順序は、$p' \le p$ および $p' \Vdash \dot{q}' \mathrel{\dot{\le}} \dot{q}$ の場合は $(p', \dot{q}') \le (p, \dot{q})$ です。最大の要素は $(\mathbb{1}, \dot{\mathbb{1}})$ です。
:::

名前 $\dot{q}$ は、セット $\operatorname{dom}(\dot{\mathbb{Q}})$ に由来しています。 $\dot{\mathbb{Q}}$ の要素の名前をすべて合わせると、適切なクラスになります。関係 $\Vdash$ は $M$ (@thm:fnam-definability) で定義できるため、新しいポーズセットは $M$ の要素になります。関係 $\le$ は推移的です。つまり、$p'' \le p' \le p$ の場合、$p''$ は、$p'$ が強制法するすべてを強制法します。

@fig:itma-two-step では、条件は $p$ 上の列内の点です。

::: figure fig:itma-two-step {fig=f9-itma-two-step width=0.95}
最初のポーズの 3 つの条件と、それらのそれぞれの上にある 2 番目のポーズの要素 $a_0, a_1, a_2$。塗りつぶされた点は $(p, \check{a}_n)$ の条件です。白丸は未解決の質問であり、バツは決して存在しない要素です。
:::

名前のセットは、次の意味で十分な大きさです。

::: lemma lem:itma-names (名前は十分だ)
名前 $\rho \in M^{\mathbb{P}}$ が $p \Vdash \rho \in \dot{\mathbb{Q}}$ の場合、$p' \le p$ と $p' \Vdash \rho = \dot{q}$ を持つ $\dot{q} \in \operatorname{dom}(\dot{\mathbb{Q}})$ が存在します。
:::

::: proof
$G$ を $p \in G$ と総称します。次に、$\rho_G \in \dot{\mathbb{Q}}_G$、つまり、$\dot{\mathbb{Q}}$ という名前のドメイン内の一部の $\dot{q}$ については、$\rho_G = \dot{q}_G$ になります。 @thm:fnam-truth により、$G$ の何らかの条件により $\rho = \dot{q}$ が強制法されます。必要に応じて、その拡張子 $p' \in G$ と $p$ が共通です。
:::

## 2 つのフィルターが 1 つのフィルターになる

$G$ を $M$ よりも $\mathbb{P}$ でジェネリックにし、$H$ を $M[G]$ よりも $\dot{\mathbb{Q}}_G$ でジェネリックとします。私たちは書きます
$$ G * H = \{(p, \dot{q}) \in \mathbb{P} * \dot{\mathbb{Q}} : p \in G \text{ and } \dot{q}_G \in H\} . $$ {#eq:itma-star}

::: theorem thm:itma-two-step (2 つのステップを 1 つで)
1. $G$ が $M$ よりも $\mathbb{P}$ でジェネリックであり、$H$ が $M[G]$ よりも $\dot{\mathbb{Q}}_G$ でジェネリックである場合、$G * H$ は $M$ よりも $\mathbb{P} * \dot{\mathbb{Q}}$ でジェネリックです。
2. $M$ 上の $\mathbb{P} * \dot{\mathbb{Q}}$ 上の各汎用フィルター $K$ は、この形式になります。ここで、$G = \{p : (p, \dot{\mathbb{1}}) \in K\}$、および $H$ は、すべての $\dot{q}_G$ と一部の $p$ の $(p, \dot{q}) \in K$ のセットです。
3. どちらの場合も、$K = G * H$ の場合は $M[K] = M[G][H]$ です。
:::

::: proof
*パート 1.* セット $K = G * H$ には最大の条件が含まれています。これには、$K$ の要素 $(p, \dot{q})$ の上に各条件 $(p_0, \dot{q}_0)$ が含まれています。$p_0 \in G$ があり、$p \in G$ は $\dot{q} \mathrel{\dot{\le}} \dot{q}_0$ を強制法するため、$\dot{q}_0$ の値は $\dot{q}$ の値より大きく、$H$ 内にあります。ここで、$(p, \dot{q})$ と $(p', \dot{q}')$ を $K$ にします。両方の値の下には $h \in H$ があり、一部の $\rho \in \operatorname{dom}(\dot{\mathbb{Q}})$ には $h = \rho_G$ があります。 @thm:fnam-truth によって、$p$ および $p'$ の下に $\rho \in \dot{\mathbb{Q}}$、$\rho \mathrel{\dot{\le}} \dot{q}$、および $\rho \mathrel{\dot{\le}} \dot{q}'$ を強制法する $r \in G$ があります。したがって、$(r, \rho) \in K$ が一般的な拡張子です。したがって、$K$ はフィルターです。

$D \in M$ を $\mathbb{P} * \dot{\mathbb{Q}}$ に密にします。 $M[G]$ で
$$ D' = \{\dot{q}_G : (p, \dot{q}) \in D \text{ for some } p \in G\} . $$
$D'$ は $\dot{\mathbb{Q}}_G$ 内で密であると主張します。 $h$ を $\dot{\mathbb{Q}}_G$ の要素とする。 $\rho \in \operatorname{dom}(\dot{\mathbb{Q}})$ で $h = \rho_G$ を書き、$p_0 \Vdash \rho \in \dot{\mathbb{Q}}$ で $p_0 \in G$ を取ります。 $E$ を、一部の $(p, \dot{q}) \in D$ が $(p_0, \rho)$ を拡張するようなすべての $p$ のセットとする。各 $p_1 \le p_0$ に対して、$(p_1, \rho)$ のペアが条件であり、$D$ に拡張子があります。したがって、$E$ は $p_0$ および $E \in M$ よりも下に密集しています。 @prop:fpos-dense-belowには$p \in G \cap E$があります。これにより、$(p, \dot{q}) \in D$ および $\dot{q}_G \le h$ を備えた $\dot{q}$ が得られます。したがって、$D'$ は密であり、$H$ はそれに適合します。つまり、$p \in G$ を備えた一部の $(p, \dot{q}) \in D$ の $\dot{q}_G \in H$ です。したがって、$K$ は $D$ と一致します。

*パート 2、フィルター $G$。* マップ $i(p) = (p, \dot{\mathbb{1}})$ は完全な埋め込み (@def:fpos-embedding) です。それは秩序を保ちます。 $(r, \dot{q})$ が $i(p)$ および $i(p')$ の共通拡張子である場合、$r$ は $p$ および $p'$ の共通拡張子です。また、$p$ は $(p, \dot{q})$ の縮小です。$r \le p$ の場合、条件 $(r, \dot{q})$ は $i(r)$ および $(p, \dot{q})$ を拡張します。したがって、$G = i^{-1}[K]$ は、@lem:fpos-dense-embedding のパート 1 により、$M$ ではなく $\mathbb{P}$ で汎用となります。 $(p, \dot{q}) \in K$ の場合、$(p, \dot{\mathbb{1}})$ は $(p, \dot{q})$ より大きいため、$p \in G$ になります。つまり$\dot{q}_G \in \dot{\mathbb{Q}}_G$。

*フィルター $H$。* 最初に以下を示します。

> (※) $(p, \dot{q}) \in K$、$(p', \dot{q}') \in \mathbb{P} * \dot{\mathbb{Q}}$、$p' \in G$、$\dot{q}_G \le \dot{q}'_G$の場合は$(p', \dot{q}') \in K$となります。

一部の $r \in G$ と $r \le p'$ では、$\dot{q} \mathrel{\dot{\le}} \dot{q}'$ が強制法されます。フィルタ $K$ には $(r, \dot{\mathbb{1}})$ が含まれるため、$(p, \dot{q})$ と $(r, \dot{\mathbb{1}})$ の共通拡張子 $(s, \sigma)$ が含まれます。次に、$s$ は $\sigma \mathrel{\dot{\le}} \dot{q} \mathrel{\dot{\le}} \dot{q}'$ を強制法します。つまり、$(s, \sigma) \le (p', \dot{q}')$、および$(p', \dot{q}') \in K$です。

(*) により、セット $H$ には、要素とともに $\dot{\mathbb{Q}}_G$ のすべての大きな要素が含まれます。 $K$ の 2 つの要素には、共通の拡張子 $(s, \sigma) \in K$ および $s \in G$ があります。したがって、$\sigma_G \in H$ は 2 つの値を下回ります。したがって、$H$ はフィルターです。ここで、$D \in M[G]$ を $\dot{\mathbb{Q}}_G$ で密にします。 $\delta$ を $D$ の名前とし、$p_0 \in G$ で $\delta$ が $\dot{\mathbb{Q}}$ の密なサブセットであることを強制法します。 $E \in M$ を $(p, \dot{q})$ と $p \Vdash \dot{q} \in \delta$ のすべての条件の集合とします。 $(p_0, \dot{\mathbb{1}})$以下が密です。 $(p, \dot{q}) \le (p_0, \dot{\mathbb{1}})$の場合。次に、$p$ は、$\delta$ が $\dot{q}$ の下に要素を持つことを強制法します。 @lem:fnam-maximum には名前があり、@lem:itma-names によって $p' \le p$ は強制法的に $\dot{q}' \in \operatorname{dom}(\dot{\mathbb{Q}})$ と等しくなります。したがって、$(p', \dot{q}') \in E$ は $(p, \dot{q})$ を拡張します。 $(p_0, \dot{\mathbb{1}}) \in K$なので$(p, \dot{q}) \in K \cap E$があります。 $p \in G$以降は$\dot{q}_G \in D \cap H$になります。

*$K$ の形式。* $G$ と $H$ の定義により、$K \subseteq G * H$ になります。逆に$(p', \dot{q}') \in G * H$にしましょう。次に、いくつかの $(p, \dot{q}) \in K$ に対して $\dot{q}'_G = \dot{q}_G$、そして (*) は $(p', \dot{q}') \in K$ を与えます。

*パート 3.* 集合 $K = G * H$ は、$G$、$H$、および $M$ の集合から計算できます。つまり、$K \in M[G][H]$、および @thm:fnam-extension のパート 4 による $M[K] \subseteq M[G][H]$ です。フィルター $G$ と $H$ は、パート 2 と同様に $K$ から計算できます。つまり、$M[G] \subseteq M[K]$ と $H \in M[K]$ です。 $M$ の代わりに $M[G]$ を使用した同じ定理により、$M[G][H] \subseteq M[K]$ が得られます。
:::

$\mathbb{Q} \in M$ の場合、$\mathbb{P} * \check{\mathbb{Q}}$ は製品 $\mathbb{P} \times \mathbb{Q}$ (@exr:itma-check-product) と同じ拡張子を与えます。

## チェーンの状態

2 つの ccc ポセットの製品には ccc は必要ありません。 2 つのステップでは、$M$ ではなく $M[G]$ で 2 番目のポーズセットの ccc を要求します。これは役に立ちます。

::: theorem thm:itma-ccc-two-step (2ステップ用のccc)
$\mathbb{P}$ が $M$ の ccc を持つようにし、$\mathbb{1}$ が $\dot{\mathbb{Q}}$ に ccc を持つように強制法します。次に、$\mathbb{P} * \dot{\mathbb{Q}}$ は $M$ に ccc を持ちます。
:::

::: proof
$(p_\alpha, \dot{q}_\alpha)$ と $\alpha < \omega_1^M$ が、ペアごとに互換性のない条件の $M$ 内のファミリーであると仮定します。 $M$ に @lem:itma-often を適用し、数え切れないほど多くの $\alpha$ について、各 $q \le p_\beta$ が $p_\alpha$ と互換性があるような $\beta$ を取得します。したがって、各 $\gamma < \omega_1^M$ について、一部の $p_\alpha$ を $\alpha \ge \gamma$ で拡張する条件は、$p_\beta$ よりも下に密集しています。

$G$ を $\mathbb{P}$ 上で $M$ と $p_\beta \in G$ 上でジェネリックにし、$K = \{\alpha < \omega_1^M : p_\alpha \in G\}$ とします。次に、$K \in M[G]$ は $\omega_1^M$ で無制限になります。 $\mathbb{P}$ には ccc があるため、この順序数は依然として $M[G]$ (@thm:cnch-ccc-cardinals) の最初の不可算基数です。したがって、$K$ は $M[G]$ では数えられません。ポセット $\dot{\mathbb{Q}}_G$ には、$M[G]$ に ccc があります。したがって、$\dot{q}_\alpha$ と $\dot{q}_{\alpha'}$ の値が等しいか互換性のある $K$ には $\alpha \ne \alpha'$ があります。どちらの場合も、$\sigma_G$ と $\sigma \in \operatorname{dom}(\dot{\mathbb{Q}})$ の一部の値が両方を下回っています。 $p_\alpha$ および $p_{\alpha'}$ より下の一部の $r \in G$ では、これが強制法されます。次に、$(r, \sigma)$ は、$(p_\alpha, \dot{q}_\alpha)$ と $(p_{\alpha'}, \dot{q}_{\alpha'})$ の共通の拡張子です。これは矛盾です。
:::

::: pitfall
定理では、$\mathbb{Q} \in M$ が $M$ に ccc を持っているだけでは十分ではありません。 $T$ が $M$ の通常の Suslin ツリーである場合、$\mathbb{P}_T$ には $M$ に ccc があり、$\mathbb{P}_T * \check{\mathbb{P}}_T$ にはありません (@prop:pcar-suslin-square)。最初のステップで数えられないブランチが追加され、その後 $\mathbb{P}_T$ の拡張機能に数えられないアンチチェーンが追加されます。
:::

::: check chk:itma-two-step
1. @ex:itma-second-posetでは$p = \{(0, 1), (2, 0)\}$とします。 $(p, \check{a}_0)$、$(p, \check{a}_1)$、$(p, \check{a}_2)$ のペアのうちどれが条件ですか?
2. その例の条件 $(\{(0, 1)\}, \check{a}_0)$ と $(\{(1, 1)\}, \check{a}_1)$ は互換性がありますか?
3. @thm:itma-ccc-two-step が ccc を持っていることの証明はどこで行われますか? 2か所あります。
4. 定義内で $\dot{q}$ が $\dot{\mathbb{Q}}$ のドメイン内に存在する必要があるのはなぜですか?
:::
