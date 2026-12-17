import React from 'react';
import type { Subject } from '../types';
import { Calculator, Network, Code, Users, Languages, GitBranch, TrendingUp, Scale, BarChart } from 'lucide-react';

interface SubjectCardProps {
  subject: Subject;
}

const iconMap = {
  calculator: Calculator,
  network: Network,
  code: Code,
  users: Users,
  languages: Languages,
  'git-branch': GitBranch,
  'trending-up': TrendingUp,
  scale: Scale,
  'bar-chart': BarChart,
};

export default function SubjectCard({ subject }: SubjectCardProps) {
  const IconComponent = iconMap[subject.icon as keyof typeof iconMap] || Code;

  return (
    <div className="bg-white rounded-xl shadow-md p-6 hover:shadow-lg transition cursor-pointer">
      <div className="flex items-center space-x-4">
        <div className="p-3 bg-blue-100 rounded-lg">
          <IconComponent className="h-6 w-6 text-blue-600" />
        </div>
        <div>
          <h3 className="text-lg font-semibold text-gray-900">{subject.name}</h3>
          <p className="text-sm text-gray-500">Accéder aux ressources</p>
        </div>
      </div>
    </div>
  );
}