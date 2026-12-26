---
title: 「リンク: D12 の P と NP」
---

## D12 のクラス {#sec:pnp-link-classes link=D12}

このセクションは、D12、第 11 章および第 12 章にリンクしています。P は、D12 (@def:npc-class-p) の [[complexity-class-p|the class P]] です。 @def:pnp-np のベリファイアは、入力 $x \# y$ を持つ D12 (@def:npc-verifier) の [[np-verifier|verifier]] であるため、NP は [[complexity-class-np|クラス NP]] (@def:npc-class-np) です。 $\le_p$ は @def:npc-reduction の [[polynomial-time-reduction|多項式時間のリダクション]] であり、[[np-complete|NP-complete]] は @def:npc-complete の意味を持ちます。

@fig:pnp-opening の表では、P は決定可能なセットに対応し、NP は c.e. に対応します。 @prop:pnp-np-sigma-one によって設定され、[[complexity-class-conp|coNP]] が co-c.e に設定されます。セット。 [[クック・レビンの定理|クックとレビンの定理]] (@thm:ckl-cook-levin) は、$K$ (@exr:rice-k-complete) の完全性に対応します。しかし、対角線は、[[p-versus-np|P vs NP]] がオープンである一方で、$K$ が決定不可能であることを証明しています。

Fischer と Rabin の限界は、[@fischer1974] と同様に推測するマシンにも当てはまります。そのため、Presburger の算術演算は NP (@fig:pnp-classes) にはありません。

::: figure fig:pnp-classes {fig=f5-pnp-classes width=1.0}
c.e 内の決定可能なセット内の NP 内の P 。セット。回文と $\mathrm{BH}$ は P にあります。SAT は NP 完全です。 Presburger の算術演算は決定可能ですが、NP にはありません。 $K$ は c.e.です。そして決定不可能であり、その補数は ce ではありません。
:::
